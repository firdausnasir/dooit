package feature_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/bills"
	"app/book"
	"app/models"
	"app/pools"
	"app/settings"
	"app/tests"
	"app/view"
)

type fields = map[string]any

const today = "2026-12-29"

// at starts the app at noon in Malaysia on a day, with a cycle that starts on day 25.
func at(t testing.TB, day string, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	client := tests.New(t, with...)
	travel(t, client, day)
	startOn(t, client, 25)
	return client
}

func travel(t testing.TB, client *laraveltest.Client, day string) {
	t.Helper()
	client.TravelTo(tests.On(t, day).Add(4 * time.Hour))
}

func startOn(t testing.TB, client *laraveltest.Client, day int) {
	t.Helper()
	err := tests.Services(client).Book.Write(client.Context(), func(ctx context.Context) error {
		return settings.Set(ctx, settings.CycleDay, strconv.Itoa(day))
	})
	if err != nil {
		t.Fatal(err)
	}
}

// send makes a change the way the interface does, from the page it is on, and returns
// the page that it leads to.
func send(client *laraveltest.Client, from, method, path string, body fields) *webtest.Response {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	client = client.From(from)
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

// saved makes a change that works, and returns its message.
func saved(t testing.TB, client *laraveltest.Client, method, path string, body fields) view.Toast {
	t.Helper()
	res := send(client, "/settings", method, path, body).AssertOK()
	if errors := res.Prop[map[string]any]("errors"); len(errors) > 0 {
		t.Fatalf("%s %s: %v", method, path, errors)
	}
	return res.Flash[view.Toast]("toast")
}

// refused makes a change that does not work, and returns the reason next to a field.
// Nothing in the database may change.
func refused(t testing.TB, client *laraveltest.Client, method, path string, body fields, field string) string {
	t.Helper()
	before := rows(t, client)
	res := send(client, "/settings", method, path, body).AssertOK().AssertInertia("Settings/Index").AssertFlashMissing("toast")
	if after := rows(t, client); after != before {
		t.Errorf("%s %s was refused, and it changed the database", method, path)
	}
	errors := res.Prop[map[string]any]("errors")
	text, _ := errors[field].(string)
	if text == "" {
		t.Errorf("%s %s: nothing is said about %s, only %v", method, path, field, errors)
	}
	return text
}

// press sends a change that the server worded, as the interface does.
func press(t testing.TB, client *laraveltest.Client, change *view.Change) view.Toast {
	t.Helper()
	if change == nil {
		t.Fatal("there is nothing to press")
	}
	return saved(t, client, strings.ToUpper(change.Method), change.URL, change.Data)
}

// same fails when a message is not this one, written as "strong text / small".
func same(t testing.TB, toast view.Toast, want string) {
	t.Helper()
	got := toast.Strong + toast.Text
	if toast.Small != "" {
		got += " / " + toast.Small
	}
	if got != want {
		t.Errorf("the message is %q, want %q", got, want)
	}
}

func formKey() string {
	key := make([]byte, 16)
	rand.Read(key)
	return hex.EncodeToString(key)
}

// billForm is the form of a monthly bill of 40.00 that is ticked, with changes.
func billForm(name, due string, with fields) fields {
	f := fields{"name": name, "due": due, "repeat": "month", "pays": "tick", "amount": "40.00", "subscription": false, "ends": "", "note": "", "key": formKey()}
	maps.Copy(f, with)
	return f
}

func addBill(t testing.TB, client *laraveltest.Client, name, due string, with fields) int64 {
	t.Helper()
	saved(t, client, http.MethodPost, "/bills", billForm(name, due, with))
	return newest(t, client, "bills")
}

// editBill saves a bill as its form has it, with changes.
func editBill(t testing.TB, client *laraveltest.Client, id int64, with fields) {
	t.Helper()
	saved(t, client, http.MethodPut, billPath(id), editForm(t, client, id, with))
}

func editForm(t testing.TB, client *laraveltest.Client, id int64, with fields) fields {
	t.Helper()
	form := client.Get(billPath(id) + "/edit").AssertOK().AssertInertia("Bills/Form").Prop[view.BillForm]("form")
	text, err := json.Marshal(form.Fields)
	if err != nil {
		t.Fatal(err)
	}
	var f fields
	if err := json.Unmarshal(text, &f); err != nil {
		t.Fatal(err)
	}
	f["dueWas"] = form.DueWas
	maps.Copy(f, with)
	return f
}

func addPool(t testing.TB, client *laraveltest.Client, name, balance, goal, by string) int64 {
	t.Helper()
	saved(t, client, http.MethodPost, "/pools", fields{"name": name, "balance": balance, "goal": goal, "by": by, "key": formKey()})
	return newest(t, client, "pools")
}

func newest(t testing.TB, client *laraveltest.Client, table string) int64 {
	t.Helper()
	id, err := db.SelectOne[int64](client.Context(), "SELECT max(id) FROM "+table)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func billPath(id int64) string { return "/bills/" + strconv.FormatInt(id, 10) }
func poolPath(id int64) string { return "/pools/" + strconv.FormatInt(id, 10) }

func home(client *laraveltest.Client) view.HomePage {
	page := client.Get("/").AssertOK().AssertInertia("Home/Index")
	return view.HomePage{
		Hero: page.Prop[view.Hero]("hero"), Left: page.Prop[view.Left]("left"), Cycle: page.Prop[view.CycleNow]("cycle"),
		Overdue: page.Prop[[]view.BillRow]("overdue"), CatchUp: page.Prop[*view.CatchUp]("catchUp"), Next: page.Prop[[]view.BillRow]("next"),
		More: page.Prop[int]("more"), Savings: page.Prop[view.Savings]("savings"), Auto: page.Prop[*view.AutoSum]("auto"),
	}
}

func billsList(client *laraveltest.Client) view.BillsList {
	return client.Get("/bills").AssertOK().AssertInertia("Bills/Index").Prop[view.BillsList]("list")
}

func billPage(client *laraveltest.Client, id int64) view.BillPage {
	return client.Get(billPath(id)).AssertOK().AssertInertia("Bills/Show").Prop[view.BillPage]("bill")
}

func poolsList(client *laraveltest.Client) view.PoolsList {
	return client.Get("/pools").AssertOK().AssertInertia("Pools/Index").Prop[view.PoolsList]("list")
}

func poolPage(client *laraveltest.Client, id int64) view.PoolPage {
	return client.Get(poolPath(id)).AssertOK().AssertInertia("Pools/Show").Prop[view.PoolPage]("pool")
}

// tick marks dates of one bill paid today, each with the bill's own amount.
func tick(t testing.TB, client *laraveltest.Client, bill int64, days ...string) view.Toast {
	t.Helper()
	return saved(t, client, http.MethodPost, "/ticks", ticks("today", bill, days...))
}

func ticks(paidOn string, bill int64, days ...string) fields {
	dates := make([]fields, len(days))
	for i, day := range days {
		dates[i] = fields{"bill": bill, "due": day}
	}
	return fields{"dates": dates, "paidOn": paidOn}
}

// stateOf is what the screens are made of.
func stateOf(t testing.TB, client *laraveltest.Client) *book.State {
	t.Helper()
	s, err := tests.Services(client).Book.State(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func billOf(t testing.TB, client *laraveltest.Client, id int64) bills.Bill {
	t.Helper()
	for _, b := range stateOf(t, client).Bills {
		if b.ID == id {
			return b
		}
	}
	t.Fatalf("there is no bill %d", id)
	return bills.Bill{}
}

func poolOf(t testing.TB, client *laraveltest.Client, id int64) pools.Pool {
	t.Helper()
	for _, p := range stateOf(t, client).Pools {
		if p.ID == id {
			return p
		}
	}
	t.Fatalf("there is no pool %d", id)
	return pools.Pool{}
}

// statusOn is how one due date stands.
func statusOn(t testing.TB, client *laraveltest.Client, bill int64, day string) bills.Status {
	t.Helper()
	d, err := date.Parse(day)
	if err != nil {
		t.Fatal(err)
	}
	due, ok := billOf(t, client, bill).On(d)
	if !ok {
		t.Fatalf("the bill is not due on %s", day)
	}
	return due.Status
}

// rows is everything that is saved, to tell whether something changed.
func rows(t testing.TB, client *laraveltest.Client) string {
	t.Helper()
	ctx := client.Context()
	return dump[models.Bill](t, ctx) + dump[models.Due](t, ctx) + dump[models.Pool](t, ctx) + dump[models.PoolEntry](t, ctx) +
		dump[models.PoolSkip](t, ctx) + dump[models.PoolPlan](t, ctx) + dump[models.Passkey](t, ctx) + dayOf(t, client)
}

func dump[T any](t testing.TB, ctx context.Context) string {
	t.Helper()
	all, err := model.Query[T]().OrderBy("id").Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	text, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func dayOf(t testing.TB, client *laraveltest.Client) string {
	t.Helper()
	day, err := settings.Get(client.Context(), settings.CycleDay)
	if err != nil {
		t.Fatal(err)
	}
	return day
}

// seed adds a bill and a pool without the login.
func seed(t testing.TB, client *laraveltest.Client) {
	t.Helper()
	owner := client.NewBrowser().ActingAs(&tests.Owner)
	addBill(t, owner, "Water", "2026-12-08", nil)
	addPool(t, owner, "Holiday", "500", "1200", "2027-07-20")
}

// moneyRows is every payment and every amount that is saved.
func moneyRows(t testing.TB, client *laraveltest.Client) string {
	t.Helper()
	ctx := client.Context()
	return dump[models.Due](t, ctx) + dump[models.PoolEntry](t, ctx) + dump[models.PoolSkip](t, ctx)
}
