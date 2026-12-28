package ledger

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"

	"app/models"
	"app/settings"
	"app/statement"
	"app/support/money"
)

// book stands in for the database, so these tests are only about the sums.
type book struct{ rows }

func (b *book) add(t *testing.T, bank, kind, last4, from, to string, txns ...statement.Row) {
	t.Helper()
	i := slices.IndexFunc(b.accounts, func(a models.Account) bool { return a.Bank == bank && a.Last4 == last4 })
	if i < 0 {
		i = len(b.accounts)
		b.accounts = append(b.accounts, models.Account{ID: int64(i + 1), Bank: bank, Type: kind, Last4: last4})
	}
	id := int64(len(b.statements) + 1)
	b.statements = append(b.statements, models.Statement{ID: id, AccountID: b.accounts[i].ID, PeriodStart: date.Of(on(t, from)), PeriodEnd: date.Of(on(t, to)), Verified: true})
	for _, r := range txns {
		b.transactions = append(b.transactions, models.Transaction{ID: int64(len(b.transactions) + 1), StatementID: id, AccountID: b.accounts[i].ID,
			TxDate: date.Of(r.Date), Description: r.Description, Amount: money.Decimal(r.Cents), Currency: money.Currency, Direction: r.Direction})
	}
}

func (b *book) remove(bank string, end time.Time) {
	for _, s := range b.statements {
		if b.accounts[s.AccountID-1].Bank == bank && s.PeriodEnd == date.Of(end) {
			b.statements = slices.DeleteFunc(b.statements, func(other models.Statement) bool { return other.ID == s.ID })
			b.transactions = slices.DeleteFunc(b.transactions, func(t models.Transaction) bool { return t.StatementID == s.ID })
			return
		}
	}
}

// ledger sorts a copy of the rows as the queries do.
func (b *book) ledger(t *testing.T, today string, cycleDay int) *Ledger {
	t.Helper()
	r := b.rows
	r.settings = map[string]string{settings.CycleDay: strconv.Itoa(cycleDay)}
	r.accounts = slices.SortedFunc(slices.Values(b.accounts), func(x, y models.Account) int {
		return cmp.Or(strings.Compare(x.Type, y.Type), strings.Compare(x.Bank, y.Bank), strings.Compare(x.Last4, y.Last4))
	})
	r.transactions = slices.SortedFunc(slices.Values(b.transactions), func(x, y models.Transaction) int {
		return cmp.Or(y.TxDate.In(time.UTC).Compare(x.TxDate.In(time.UTC)), cmp.Compare(x.ID, y.ID))
	})
	l, err := r.ledger(on(t, today))
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func on(t *testing.T, day string) time.Time {
	t.Helper()
	d, err := time.Parse(time.DateOnly, day)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func out(t *testing.T, day, description string, cents int64) statement.Row {
	t.Helper()
	return statement.Row{Date: on(t, day), Description: description, Cents: cents, Direction: statement.MoneyOut}
}

func text(p Period) string { return p.Start.Format(time.DateOnly) + " " + p.End.Format(time.DateOnly) }

func addsUp(t *testing.T, m month) {
	t.Helper()
	var cards, categories int64
	for _, c := range m.Cards {
		cards += c.Cents
	}
	for _, c := range m.Categories {
		categories += c.Cents
	}
	if cards != m.Cents || categories != m.Cents {
		t.Errorf("%s: total %d, but cards %d, categories %d", monthName(m.Period), m.Cents, cards, categories)
	}
}

func TestMonths(t *testing.T) {
	for _, c := range []struct {
		cycleDay       int
		day, want, ref string
	}{
		{25, "2026-12-24", "2026-11-25 2026-12-24", "2026-12"}, {25, "2026-12-25", "2026-12-25 2027-01-24", "2027-01"},
		{1, "2026-02-28", "2026-02-01 2026-02-28", "2026-02"}, {31, "2026-02-28", "2026-02-28 2026-03-30", "2026-03"},
		{31, "2026-02-27", "2026-01-31 2026-02-27", "2026-02"}, {30, "2028-02-29", "2028-02-29 2028-03-29", "2028-03"},
	} {
		if p := MonthOf(on(t, c.day), c.cycleDay); text(p) != c.want || ref(p) != c.ref {
			t.Errorf("cycleDay %d, %s: got %s %s, want %s %s", c.cycleDay, c.day, text(p), ref(p), c.want, c.ref)
		}
	}
	// For every start day the months join up without a gap or an overlap.
	for cycleDay := 1; cycleDay <= 31; cycleDay++ {
		l := &Ledger{cycleDay: cycleDay}
		for p := MonthOf(on(t, "2028-06-15"), cycleDay); p.Start.Year() > 2025; {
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
func threeAccounts(t *testing.T, bankUntil string) *book {
	t.Helper()
	store := &book{}
	store.add(t, "Selasih", statement.Credit, "4417", "2026-04-13", "2026-05-12", out(t, "2026-04-26", "SHOP A", 10000), out(t, "2026-05-11", "SHOP A", 700))
	store.add(t, "Selasih", statement.Credit, "4417", "2026-05-13", "2026-06-12", out(t, "2026-05-26", "SHOP A", 15000), out(t, "2026-06-12", "SHOP A", 900))
	store.add(t, "Pinang", statement.Credit, "0962", "2026-04-19", "2026-05-18", out(t, "2026-05-01", "SHOP B", 5000))
	store.add(t, "Pinang", statement.Credit, "0962", "2026-05-19", "2026-06-18", out(t, "2026-06-01", "SHOP B", 2000))
	store.add(t, "Meranti", statement.Debit, "7350", "2026-04-01", "2026-04-30", out(t, "2026-04-27", "HOME LOAN", 100000))
	store.add(t, "Meranti", statement.Debit, "7350", "2026-05-01", bankUntil, out(t, "2026-05-27", "HOME LOAN", 100000))
	return store
}

func TestStatusOfAMonth(t *testing.T) {
	store := threeAccounts(t, "2026-05-31")
	june := MonthEndingIn(2026, 6, 25)
	if m := store.ledger(t, "2026-06-28", 25).month(june); m.Status != statusWaiting || m.Final != on(t, "2026-07-18") {
		t.Errorf("28 June: %s, final %s", m.Status, m.Final)
	}
	// The bank's June statement is due three days after the month ends.
	for day, want := range map[string]string{"2026-07-02": statusWaiting, "2026-07-03": statusMissing} {
		if m := store.ledger(t, day, 25).month(june); m.Status != want {
			t.Errorf("%s: %s, want %s", day, m.Status, want)
		}
	}
	store.add(t, "Selasih", statement.Credit, "4417", "2026-06-13", "2026-07-12", out(t, "2026-06-20", "SHOP A", 100))
	store.add(t, "Pinang", statement.Credit, "0962", "2026-06-19", "2026-07-18", out(t, "2026-06-20", "SHOP B", 100))
	store.add(t, "Meranti", statement.Debit, "7350", "2026-06-01", "2026-06-30", out(t, "2026-06-20", "SHOP C", 100))
	l := store.ledger(t, "2026-07-20", 25)
	if m := l.month(june); m.Status != statusFull || m.Cents != 118200 {
		t.Errorf("all in: %s, %d", m.Status, m.Cents)
	}
	if months := l.months(); ref(months[l.openOn(months)].Period) != "2026-06" || ref(months[0].Period) != "2026-07" {
		t.Error("it does not open on June")
	}

	// A deleted statement in the middle leaves days without one.
	store.remove("Pinang", on(t, "2026-06-18"))
	if m := store.ledger(t, "2026-07-20", 25).month(june); m.Status != statusMissing {
		t.Errorf("after deleting a statement: %s", m.Status)
	}
}

func TestComparison(t *testing.T) {
	l := threeAccounts(t, "2026-05-31").ledger(t, "2026-06-28", 25)
	c := l.compare(MonthEndingIn(2026, 6, 25))
	if c == nil {
		t.Fatal("no comparison")
	}
	got := []string{}
	for _, r := range c.Cards {
		got = append(got, r.Last4+" "+text(r.Now)+" "+text(r.Was)+" "+money.Decimal(r.Diff)+r.Out)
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
	l := store.ledger(t, "2026-08-25", 25)
	open, _ := l.questions()
	if len(open) != 3 || open[0].Kind != askUse {
		t.Fatalf("questions = %+v", open)
	}
	for _, a := range l.accounts {
		i := slices.IndexFunc(store.accounts, func(m models.Account) bool { return m.ID == a.ID })
		store.accounts[i].ClosedOn = l.cover[a.ID].End.Format(time.DateOnly)
	}
	l = store.ledger(t, "2026-08-25", 25)
	if open, _ := l.questions(); len(open) != 0 {
		t.Errorf("still asking %+v", open)
	}
	if m := l.month(MonthEndingIn(2026, 6, 25)); m.Status != statusFull {
		t.Errorf("June is %s", m.Status)
	}
}

func TestTransfers(t *testing.T) {
	store := &book{}
	store.add(t, "Meranti", statement.Debit, "7350", "2026-05-01", "2026-06-30",
		out(t, "2026-05-28", "INSTANT TRANSFER 0012345 SIMPANAN CONTOH", 5000),
		out(t, "2026-06-28", "INSTANT TRANSFER 0098765 SIMPANAN CONTOH", 7000),
		out(t, "2026-06-02", "DUITNOW QR KEDAI CONTOH", 1000),
		out(t, "2026-06-08", "CREDIT CARD PAYMENT BANK LAIN", 90000))
	june := MonthEndingIn(2026, 6, 25)
	open, _ := store.ledger(t, "2026-07-02", 25).questions()
	got := []string{}
	for _, q := range open {
		got = append(got, fmt.Sprintf("%s|%s|%s|%d", q.Kind, q.Label, money.Decimal(q.Cents), q.Count))
	}
	// One question per name, none about a shop, and one about the unknown card.
	if s := strings.Join(got, ","); s != "card|A card that is not here|900.00|1,transfer|SIMPANAN CONTOH|120.00|2" {
		t.Fatalf("questions = %s", s)
	}
	card, transfer := open[0].Key, open[1].Key
	for _, c := range []struct{ about, answer, total, category string }{
		{transfer, "", "60.00", categoryTransfers}, {transfer, AnswerOther, "60.00", categoryTransfers},
		{transfer, AnswerLoan, "60.00", categoryLoans}, {transfer, AnswerOwn, "10.00", categoryTransfers},
		{card, AnswerCount, "910.00", categoryTransfers},
	} {
		store.answers = map[string]string{transfer: store.answers[transfer], card: store.answers[card]}
		store.answers[c.about] = c.answer
		m := store.ledger(t, "2026-07-02", 25).month(june)
		if money.Decimal(m.Cents) != c.total {
			t.Errorf("%q: total %s, want %s", c.answer, money.Decimal(m.Cents), c.total)
		}
		if !strings.Contains(fmt.Sprint(m.Categories), c.category) {
			t.Errorf("%q: categories %v", c.answer, m.Categories)
		}
		if known := m.Unpaid == nil; known != (c.answer == AnswerCount) {
			t.Errorf("%q: unpaid %v", c.answer, m.Unpaid)
		}
	}
	if _, answered := store.ledger(t, "2026-07-02", 25).questions(); len(answered) != 2 {
		t.Errorf("%d answers", len(answered))
	}
}

// Whatever the start day, every total is the sum of its cards and of its
// categories, and no money is lost between months.
func TestTotalsAddUpForEveryCycleDay(t *testing.T) {
	store := threeAccounts(t, "2026-05-31")
	for cycleDay := 1; cycleDay <= 31; cycleDay++ {
		var total int64
		for _, m := range store.ledger(t, "2026-07-20", cycleDay).months() {
			addsUp(t, m)
			total += m.Cents
		}
		if total != 233600 {
			t.Errorf("cycleDay %d: %d", cycleDay, total)
		}
	}
}
