package main

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

func lockedSample(t *testing.T) []byte {
	t.Helper()
	pdf, err := os.ReadFile("testdata/locked.pdf") // password "secret", copying not allowed
	if err != nil {
		t.Fatal(err)
	}
	return pdf
}

func out(t *testing.T, day, description string, cents int64) Row {
	t.Helper()
	return Row{Date: on(t, day), Description: description, Cents: cents, Direction: moneyOut}
}

func add(t *testing.T, store *Store, bank, kind, last4, from, to string, rows ...Row) {
	t.Helper()
	name := bank + last4 + from + to
	if _, err := store.Import(t.Context(), name, []byte(name), &Statement{Bank: bank, Type: kind, Last4: last4, Start: on(t, from), End: on(t, to), Rows: rows, Verified: true}); err != nil {
		t.Fatal(err)
	}
}

func text(p Period) string { return p.Start.Format(dateFormat) + " " + p.End.Format(dateFormat) }

func TestMonths(t *testing.T) {
	for _, c := range []struct {
		cycleDay       int
		day, want, ref string
	}{
		{25, "2026-12-24", "2026-11-25 2026-12-24", "2026-12"}, {25, "2026-12-25", "2026-12-25 2027-01-24", "2027-01"},
		{1, "2026-02-28", "2026-02-01 2026-02-28", "2026-02"}, {31, "2026-02-28", "2026-02-28 2026-03-30", "2026-03"},
		{31, "2026-02-27", "2026-01-31 2026-02-27", "2026-02"}, {30, "2028-02-29", "2028-02-29 2028-03-29", "2028-03"},
	} {
		if p := monthOf(on(t, c.day), c.cycleDay); text(p) != c.want || ref(p) != c.ref {
			t.Errorf("cycleDay %d, %s: got %s %s, want %s %s", c.cycleDay, c.day, text(p), ref(p), c.want, c.ref)
		}
	}
	// For every start day the months join up without a gap or an overlap.
	for cycleDay := 1; cycleDay <= 31; cycleDay++ {
		l := &ledger{cycleDay: cycleDay}
		for p := monthOf(on(t, "2028-06-15"), cycleDay); p.Start.Year() > 2025; {
			before := l.before(p)
			if !before.End.AddDate(0, 0, 1).Equal(p.Start) {
				t.Fatalf("cycleDay %d: %s then %s", cycleDay, text(before), text(p))
			}
			p = before
		}
	}
}

func TestClosingDays(t *testing.T) {
	period := func(from, to string) Period { return Period{on(t, from), on(t, to)} }
	c := newCoverage([]Period{period("2026-04-13", "2026-05-13"), period("2026-05-15", "2026-06-12")})
	if len(c.holes) != 0 || c.closing != 13 {
		t.Errorf("a closing day that moved by one: holes %v, closing %d", c.holes, c.closing)
	}
	if next := c.upcoming(on(t, "2026-06-24")); len(next) != 1 || text(next[0]) != "2026-06-13 2026-07-13" {
		t.Errorf("upcoming = %v", next)
	}
	c = newCoverage([]Period{period("2026-01-01", "2026-01-31"), period("2026-02-01", "2026-02-28"), period("2026-05-01", "2026-05-31")})
	if len(c.holes) != 1 || text(c.holes[0]) != "2026-03-01 2026-04-30" {
		t.Errorf("holes = %v", c.holes)
	}
	if next := c.nextClose(on(t, "2026-05-31")); next != on(t, "2026-06-30") {
		t.Errorf("month end moves to %s", next)
	}
}

// threeAccounts has two cards closing on the 12th and 18th and a bank account
// that closes at the end of the month.
func threeAccounts(t *testing.T, bankUntil string) *Store {
	t.Helper()
	store := newTestStore(t)
	add(t, store, "Selasih", accountCredit, "4417", "2026-04-13", "2026-05-12", out(t, "2026-04-26", "SHOP A", 10000), out(t, "2026-05-11", "SHOP A", 700))
	add(t, store, "Selasih", accountCredit, "4417", "2026-05-13", "2026-06-12", out(t, "2026-05-26", "SHOP A", 15000), out(t, "2026-06-12", "SHOP A", 900))
	add(t, store, "Pinang", accountCredit, "0962", "2026-04-19", "2026-05-18", out(t, "2026-05-01", "SHOP B", 5000))
	add(t, store, "Pinang", accountCredit, "0962", "2026-05-19", "2026-06-18", out(t, "2026-06-01", "SHOP B", 2000))
	add(t, store, "Meranti", accountDebit, "7350", "2026-04-01", "2026-04-30", out(t, "2026-04-27", "HOME LOAN", 100000))
	add(t, store, "Meranti", accountDebit, "7350", "2026-05-01", bankUntil, out(t, "2026-05-27", "HOME LOAN", 100000))
	return store
}

func TestStatusOfAMonth(t *testing.T) {
	store := threeAccounts(t, "2026-05-31")
	june := monthEndingIn(2026, 6, 25)
	if m := ledgerOf(t, store, "2026-06-28", 25).month(june); m.Status != statusWaiting || m.Final != on(t, "2026-07-18") {
		t.Errorf("28 June: %s, final %s", m.Status, m.Final)
	}
	// The bank's June statement is due three days after the month ends.
	for day, want := range map[string]string{"2026-07-02": statusWaiting, "2026-07-03": statusMissing} {
		if m := ledgerOf(t, store, day, 25).month(june); m.Status != want {
			t.Errorf("%s: %s, want %s", day, m.Status, want)
		}
	}
	add(t, store, "Selasih", accountCredit, "4417", "2026-06-13", "2026-07-12", out(t, "2026-06-20", "SHOP A", 100))
	add(t, store, "Pinang", accountCredit, "0962", "2026-06-19", "2026-07-18", out(t, "2026-06-20", "SHOP B", 100))
	add(t, store, "Meranti", accountDebit, "7350", "2026-06-01", "2026-06-30", out(t, "2026-06-20", "SHOP C", 100))
	l := ledgerOf(t, store, "2026-07-20", 25)
	if m := l.month(june); m.Status != statusFull || m.Cents != 118200 {
		t.Errorf("all in: %s, %d", m.Status, m.Cents)
	}
	if months := l.months(); ref(months[l.openOn(months)].Period) != "2026-06" || ref(months[0].Period) != "2026-07" {
		t.Error("it does not open on June")
	}

	// A deleted statement in the middle leaves days without one.
	statements, _ := store.Statements(t.Context())
	for _, s := range statements {
		if s.Bank == "Pinang" && s.End == on(t, "2026-06-18") {
			store.DeleteStatement(t.Context(), s.ID)
		}
	}
	if m := ledgerOf(t, store, "2026-07-20", 25).month(june); m.Status != statusMissing {
		t.Errorf("after deleting a statement: %s", m.Status)
	}
}

func TestComparison(t *testing.T) {
	l := ledgerOf(t, threeAccounts(t, "2026-05-31"), "2026-06-28", 25)
	c := l.compare(monthEndingIn(2026, 6, 25))
	if c == nil {
		t.Fatal("no comparison")
	}
	got := []string{}
	for _, r := range c.Cards {
		got = append(got, r.Last4+" "+text(r.Now)+" "+text(r.Was)+" "+decimal(r.Diff)+r.Out)
	}
	// Cards stop two days before they close, because the last purchases post late.
	want := "0962 2026-05-25 2026-06-16 2026-04-25 2026-05-16 -30.00\n4417 2026-05-25 2026-06-10 2026-04-25 2026-05-10 50.00\n7350 2026-05-25 2026-05-31 2026-04-25 2026-04-30 0.00"
	if s := strings.Join(got, "\n"); s != want {
		t.Errorf("got:\n%s\nwant:\n%s", s, want)
	}
	if c.Now-c.Was != 2000 || c.Whole {
		t.Errorf("difference %d, whole %t", c.Now-c.Was, c.Whole)
	}
}

func TestCardNoLongerUsed(t *testing.T) {
	store := threeAccounts(t, "2026-05-31")
	l := ledgerOf(t, store, "2026-08-25", 25)
	open, _ := l.questions()
	if len(open) != 3 || open[0].Kind != askUse {
		t.Fatalf("questions = %+v", open)
	}
	for _, a := range l.accounts {
		closed := l.cover[a.ID].End.Format(dateFormat)
		if err := store.SetCard(t.Context(), a.ID, CardChange{Closed: &closed}); err != nil {
			t.Fatal(err)
		}
	}
	l = ledgerOf(t, store, "2026-08-25", 25)
	if open, _ := l.questions(); len(open) != 0 {
		t.Errorf("still asking %+v", open)
	}
	if m := l.month(monthEndingIn(2026, 6, 25)); m.Status != statusFull {
		t.Errorf("June is %s", m.Status)
	}
	// A newer statement puts the card back in use.
	add(t, store, "Selasih", accountCredit, "4417", "2026-06-13", "2026-07-12", out(t, "2026-06-20", "SHOP A", 100))
	if a, _ := ledgerOf(t, store, "2026-08-25", 25).account(1); !a.Closed.IsZero() {
		t.Error("the card is still marked as not in use")
	}
}

func TestTransfers(t *testing.T) {
	store := newTestStore(t)
	add(t, store, "Meranti", accountDebit, "7350", "2026-05-01", "2026-06-30",
		out(t, "2026-05-28", "INSTANT TRANSFER 0012345 SIMPANAN CONTOH", 5000),
		out(t, "2026-06-28", "INSTANT TRANSFER 0098765 SIMPANAN CONTOH", 7000),
		out(t, "2026-06-02", "DUITNOW QR KEDAI CONTOH", 1000),
		out(t, "2026-06-08", "CREDIT CARD PAYMENT BANK LAIN", 90000))
	june := monthEndingIn(2026, 6, 25)
	open, _ := ledgerOf(t, store, "2026-07-02", 25).questions()
	got := []string{}
	for _, q := range open {
		got = append(got, fmt.Sprintf("%s|%s|%s|%d", q.Kind, q.Label, decimal(q.Cents), q.Count))
	}
	// One question per name, none about a shop, and one about the unknown card.
	if s := strings.Join(got, ","); s != "card|A card that is not here|900.00|1,transfer|SIMPANAN CONTOH|120.00|2" {
		t.Fatalf("questions = %s", s)
	}
	card, transfer := open[0].Key, open[1].Key
	for _, c := range []struct{ about, answer, total, category string }{
		{transfer, "", "60.00", categoryTransfers}, {transfer, answerOther, "60.00", categoryTransfers},
		{transfer, answerLoan, "60.00", categoryLoans}, {transfer, answerOwn, "10.00", categoryTransfers},
		{card, answerCount, "910.00", categoryTransfers},
	} {
		if err := store.SetAnswer(t.Context(), c.about, c.answer); err != nil {
			t.Fatal(err)
		}
		m := ledgerOf(t, store, "2026-07-02", 25).month(june)
		if decimal(m.Cents) != c.total {
			t.Errorf("%q: total %s, want %s", c.answer, decimal(m.Cents), c.total)
		}
		if !strings.Contains(fmt.Sprint(m.Categories), c.category) {
			t.Errorf("%q: categories %v", c.answer, m.Categories)
		}
		if known := m.Unpaid == nil; known != (c.answer == answerCount) {
			t.Errorf("%q: unpaid %v", c.answer, m.Unpaid)
		}
	}
	if _, answered := ledgerOf(t, store, "2026-07-02", 25).questions(); len(answered) != 2 {
		t.Errorf("%d answers", len(answered))
	}
}

// Whatever the start day, every total is the sum of its cards and of its
// categories, and no money is lost between months.
func TestTotalsAddUpForEveryCycleDay(t *testing.T) {
	store := threeAccounts(t, "2026-05-31")
	for cycleDay := 1; cycleDay <= 31; cycleDay++ {
		var total int64
		for _, m := range ledgerOf(t, store, "2026-07-20", cycleDay).months() {
			addsUp(t, m)
			total += m.Cents
		}
		if total != 233600 {
			t.Errorf("cycleDay %d: %d", cycleDay, total)
		}
	}
}
