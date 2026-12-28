// Package ledger works out what was spent each month.
package ledger

import (
	"cmp"
	"slices"
	"sort"
	"strings"
	"time"

	"app/statement"
)

// Malaysia decides what "today" is. Statement dates have no time zone.
var Malaysia = time.FixedZone("MYT", 8*60*60)

func ymd(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// clampedDate is a day of the month, or the month's last day when it is shorter.
func clampedDate(y int, m time.Month, day int) time.Time {
	return ymd(y, m, min(day, ymd(y, m+1, 0).Day()))
}

func isMonthEnd(d time.Time) bool { return d.AddDate(0, 0, 1).Day() == 1 }

// monthBefore is the same date one month earlier. The end of a month stays the
// end of a month.
func monthBefore(d time.Time) time.Time {
	day := d.Day()
	if isMonthEnd(d) {
		day = 31
	}
	return clampedDate(d.Year(), d.Month()-1, day)
}

type Period struct{ Start, End time.Time }

func (p Period) contains(day time.Time) bool { return !day.Before(p.Start) && !day.After(p.End) }
func (p Period) overlaps(q Period) bool      { return !p.Start.After(q.End) && !p.End.Before(q.Start) }

// A month, or cycle, starts on a day the owner chooses and ends the day before the
// next one starts. It is named after the calendar month it ends in: with the 25th,
// 25 May to 24 June is June. With the 1st it is the calendar month.
func MonthEndingIn(y int, m time.Month, cycleDay int) Period {
	if cycleDay <= 1 {
		return Period{ymd(y, m, 1), ymd(y, m+1, 0)}
	}
	return Period{clampedDate(y, m-1, cycleDay), clampedDate(y, m, cycleDay).AddDate(0, 0, -1)}
}

func MonthOf(day time.Time, cycleDay int) Period {
	if p := MonthEndingIn(day.Year(), day.Month(), cycleDay); !day.After(p.End) {
		return p
	}
	return MonthEndingIn(day.Year(), day.Month()+1, cycleDay)
}

// ParseRef reads a month as addresses write it, such as "2026-06".
func ParseRef(text string) (time.Time, error) { return time.Parse("2006-01", text) }

func ref(p Period) string       { return p.End.Format("2006-01") }
func monthName(p Period) string { return p.End.Format("January 2006") }

const (
	statementArrives = 3 // days after a card closes until its statement counts as missing
	coverSlip        = 3 // closing days move around weekends, so smaller gaps are not gaps
	latePosting      = 2 // purchases in the last days before closing often land on the next statement
)

// coverage is the days a card's statements cover.
type coverage struct {
	Period
	holes   []Period
	closing int // day of the month its statement closes, 31 for the end
}

func newCoverage(periods []Period) coverage {
	slices.SortFunc(periods, func(a, b Period) int { return cmp.Or(a.Start.Compare(b.Start), a.End.Compare(b.End)) })
	c := coverage{Period: periods[0]}
	ends := []time.Time{}
	for _, p := range periods {
		if p.Start.After(c.End.AddDate(0, 0, coverSlip+1)) {
			c.holes = append(c.holes, Period{c.End.AddDate(0, 0, 1), p.Start.AddDate(0, 0, -1)})
		}
		if p.End.After(c.End) {
			c.End = p.End
		}
		ends = append(ends, p.End)
	}
	slices.SortFunc(ends, time.Time.Compare)
	ends = slices.Compact(ends)
	c.closing = c.End.Day()
	if n := len(ends); n == 1 && isMonthEnd(c.End) {
		c.closing = 31
	} else if n > 1 {
		if before := ends[n-2].Day(); before > c.closing && before-c.closing <= coverSlip {
			c.closing = before
		}
	}
	return c
}

// nextClose is when the statement after the one ending on day closes.
func (c coverage) nextClose(day time.Time) time.Time {
	next := clampedDate(day.Year(), day.Month(), c.closing)
	if !next.After(day.AddDate(0, 0, 7)) {
		next = clampedDate(day.Year(), day.Month()+1, c.closing)
	}
	return next
}

func (c coverage) hole(p Period) *Period {
	for _, h := range c.holes {
		if h.overlaps(p) {
			return &h
		}
	}
	return nil
}

// upcoming lists the statements still to come that are needed to cover a day.
func (c coverage) upcoming(until time.Time) []Period {
	var out []Period
	for last := c.End; last.Before(until); {
		next := c.nextClose(last)
		out = append(out, Period{last.AddDate(0, 0, 1), next})
		last = next
	}
	return out
}

// effect is what a transaction adds to spending.
func effect(t Txn) int64 {
	switch t.Kind {
	case kindSpend:
		return t.Cents
	case kindRefund:
		return -t.Cents
	default:
		return 0
	}
}

// Ledger is everything the screens are computed from.
type Ledger struct {
	today      time.Time
	cycleDay   int
	txns       []Txn // newest first, classified
	accounts   []Account
	statements []Statement
	answers    map[string]string
	cover      map[int64]coverage
}

func New(today time.Time, cycleDay int, txns []Txn, accounts []Account, statements []Statement, answers map[string]string) *Ledger {
	classify(txns, answers)
	l := &Ledger{today, cycleDay, txns, accounts, statements, answers, map[int64]coverage{}}
	// A card with no purchases in a period is absent from that statement. It is
	// still covered if it normally shares a PDF with the statement's first card.
	shared := map[int64]map[int64]bool{}
	for _, s := range statements {
		if shared[s.AccountID] == nil {
			shared[s.AccountID] = map[int64]bool{}
		}
		for _, card := range s.Cards {
			shared[s.AccountID][card] = true
		}
	}
	rows := map[int64]int{}
	for _, t := range txns {
		rows[t.StatementID]++
	}
	for i := range statements {
		statements[i].Rows = rows[statements[i].ID]
	}
	periods := map[int64][]Period{}
	for _, s := range statements {
		for card := range shared[s.AccountID] {
			periods[card] = append(periods[card], Period{s.Start, s.End})
		}
	}
	for card, p := range periods {
		l.cover[card] = newCoverage(p)
	}
	return l
}

// during returns the transactions of a period. They are in date order, newest
// first, so this does not look at the rest.
func (l *Ledger) during(p Period) []Txn {
	from := sort.Search(len(l.txns), func(i int) bool { return !l.txns[i].Date.After(p.End) })
	to := sort.Search(len(l.txns), func(i int) bool { return l.txns[i].Date.Before(p.Start) })
	return l.txns[from:max(from, to)]
}

// MonthEndingIn is the month with that name, for the owner's start day.
func (l *Ledger) MonthEndingIn(y int, m time.Month) Period { return MonthEndingIn(y, m, l.cycleDay) }

// Covered is the days from the first to the last statement of a card.
func (l *Ledger) Covered(card int64) Period { return l.cover[card].Period }

// Shop is the description of a transaction.
func (l *Ledger) Shop(transaction int64) (string, bool) {
	i := slices.IndexFunc(l.txns, func(t Txn) bool { return t.ID == transaction })
	if i < 0 {
		return "", false
	}
	return l.txns[i].Description, true
}

func (l *Ledger) before(p Period) Period { return MonthOf(p.Start.AddDate(0, 0, -1), l.cycleDay) }

func (l *Ledger) Account(id int64) (Account, bool) {
	i := slices.IndexFunc(l.accounts, func(a Account) bool { return a.ID == id })
	if i < 0 {
		return Account{}, false
	}
	return l.accounts[i], true
}

// overdue lists the statements of a card that should have arrived by now.
func (l *Ledger) Overdue(a Account) []Period {
	if !a.Closed.IsZero() {
		return nil
	}
	return slices.DeleteFunc(l.cover[a.ID].upcoming(l.today), func(p Period) bool { return !l.arrived(p) })
}

func (l *Ledger) arrived(p Period) bool {
	return !p.End.AddDate(0, 0, statementArrives).After(l.today)
}

// cardMonth is one card in one month.
type cardMonth struct {
	Account
	Cents   int64
	None    bool // no statement reaches this month
	In      bool // statements cover all of it
	Until   time.Time
	Final   time.Time // when the last statement it waits for closes
	Missing []Period
}

func (l *Ledger) cardMonth(a Account, m Period) (cardMonth, bool) {
	c := l.cover[a.ID]
	out := cardMonth{Account: a, Until: c.End}
	if c.Start.After(m.End) || !a.Closed.IsZero() && a.Closed.Before(m.Start) {
		return out, false
	}
	needed := m.End
	if !a.Closed.IsZero() && a.Closed.Before(needed) {
		needed = a.Closed
	}
	upcoming := c.upcoming(needed)
	for _, p := range upcoming {
		if l.arrived(p) {
			out.Missing = append(out.Missing, p)
		}
		out.Final = p.End
	}
	hole := c.hole(m)
	if hole != nil {
		out.Missing = append([]Period{*hole}, out.Missing...)
	}
	out.In = len(upcoming) == 0 && hole == nil
	out.None = c.End.Before(m.Start) || hole != nil && !hole.Start.After(m.Start) && !hole.End.Before(m.End)
	return out, true
}

// open is the end of the month that the card's statements do not reach yet.
func (c cardMonth) open(m Period) Period {
	start := c.Until.AddDate(0, 0, 1)
	if start.Before(m.Start) {
		start = m.Start
	}
	return Period{start, m.End}
}

const (
	statusFull    = "full"
	statusWaiting = "waiting"
	statusMissing = "missing"
	statusNone    = "none"
)

type month struct {
	Period
	Cents      int64
	Cards      []cardMonth
	Categories []categoryTotal // largest first, Other last
	Status     string
	Final      time.Time  // waiting: when the last statement closes
	Open       Period     // waiting: the days that are not on a statement yet
	First      *Account   // missing: the first card's statements start after the month does
	Unpaid     *Txn       // missing: a payment to a card that is not here
	Compare    *comparing // against the month before
	Unverified []Statement
}

type categoryTotal struct {
	Name  string
	Cents int64
}

func (l *Ledger) firstCard() (first Account, ok bool) {
	for _, a := range l.accounts {
		if _, covered := l.cover[a.ID]; covered && (!ok || l.cover[a.ID].Start.Before(l.cover[first.ID].Start)) {
			first, ok = a, true
		}
	}
	return first, ok
}

// unpaired returns the newest payment in a month to a card that is not here. A
// payment that a coming statement may still explain is left out.
func (l *Ledger) unpaired(m Period) *Txn {
	txns := l.during(m)
	for i := range txns {
		if txns[i].Unpaired && !l.mayStillPair(txns[i]) {
			return &txns[i]
		}
	}
	return nil
}

func (l *Ledger) mayStillPair(t Txn) bool {
	return slices.ContainsFunc(l.accounts, func(a Account) bool {
		return a.Type == statement.Credit && a.Closed.IsZero() && l.cover[a.ID].End.Before(t.Date.AddDate(0, 0, 3))
	})
}

func (l *Ledger) month(m Period) month {
	out := month{Period: m, Status: statusFull}
	cards, categories := map[int64]int64{}, map[string]int64{}
	txns := l.during(m)
	for _, t := range txns {
		if cents := effect(t); cents != 0 {
			out.Cents += cents
			cards[t.AccountID] += cents
			categories[t.Category] += cents
		}
	}
	waiting, reached := false, false
	for _, a := range l.accounts {
		c, in := l.cardMonth(a, m)
		c.Cents = cards[a.ID]
		if !in {
			// A purchase can carry a date before its statement starts.
			if c.Cents != 0 {
				out.Cards = append(out.Cards, c)
			}
			continue
		}
		out.Cards = append(out.Cards, c)
		reached = reached || !c.None
		if len(c.Missing) > 0 {
			out.Status = statusMissing
		}
		if !c.In {
			waiting = true
			if open := c.open(m); out.Open.Start.IsZero() || open.Start.Before(out.Open.Start) {
				out.Open = open
			}
			if c.Final.After(out.Final) {
				out.Final = c.Final
			}
		}
	}
	first, ok := l.firstCard()
	if ok && l.cover[first.ID].Start.After(m.Start.AddDate(0, 0, coverSlip)) {
		out.First, out.Status = &first, statusMissing
	}
	switch {
	case !reached && len(txns) == 0:
		out.Status = statusNone
	case out.Status == statusMissing:
	case waiting:
		out.Status = statusWaiting
	default:
		if out.Unpaid = l.unpaired(m); out.Unpaid != nil {
			out.Status = statusMissing
		}
	}
	slices.SortStableFunc(out.Cards, func(a, b cardMonth) int { return cmp.Compare(b.Cents, a.Cents) })
	for name, cents := range categories {
		out.Categories = append(out.Categories, categoryTotal{name, cents})
	}
	slices.SortFunc(out.Categories, func(a, b categoryTotal) int {
		if (a.Name == categoryOther) != (b.Name == categoryOther) {
			return map[bool]int{true: 1, false: -1}[a.Name == categoryOther]
		}
		return cmp.Or(cmp.Compare(b.Cents, a.Cents), strings.Compare(a.Name, b.Name))
	})
	for _, s := range l.statements {
		if !s.Verified && m.overlaps(Period{s.Start, s.End}) {
			out.Unverified = append(out.Unverified, s)
		}
	}
	out.Compare = l.compare(m)
	return out
}

func (l *Ledger) spent(card int64, p Period) (cents int64) {
	for _, t := range l.during(p) {
		if t.AccountID == card {
			cents += effect(t)
		}
	}
	return cents
}

// comparing sets a month against the same days of the month before, card by
// card, so a card whose statement is not in yet does not look like a saving.
type comparing struct {
	With     Period
	Now, Was int64
	Whole    bool // every card is compared over the whole month
	Cards    []cardCompare
}

type cardCompare struct {
	Account
	Out      string // why it is left out, or empty
	Now, Was Period
	Diff     int64
	Whole    bool
}

func (l *Ledger) compare(m Period) *comparing {
	was := l.before(m)
	if l.unpaired(m) != nil || l.unpaired(was) != nil {
		return nil
	}
	out := &comparing{With: was, Whole: true}
	used := 0
	for _, a := range l.accounts {
		s, in := l.cardMonth(a, m)
		if !in {
			continue
		}
		c, row := l.cover[a.ID], cardCompare{Account: a}
		until, untilWas := m.End, was.End
		if !s.In || c.End.Before(m.End) {
			until = c.End
			if !s.In && a.Type == statement.Credit {
				until = until.AddDate(0, 0, -latePosting)
			}
			if until.Before(m.End) {
				untilWas = monthBefore(until)
			} else {
				until = m.End
			}
		}
		row.Now, row.Was = Period{m.Start, until}, Period{was.Start, untilWas}
		switch {
		case s.None, until.Before(m.Start):
			row.Out = "No statement yet"
		case c.Start.After(was.Start.AddDate(0, 0, coverSlip)):
			row.Out = "First statement starts " + shortDay(c.Start)
		case c.hole(row.Now) != nil, c.hole(row.Was) != nil:
			row.Out = "A statement is missing"
		default:
			now, before := l.spent(a.ID, row.Now), l.spent(a.ID, row.Was)
			row.Diff, row.Whole = now-before, until.Equal(m.End)
			out.Now, out.Was, out.Whole = out.Now+now, out.Was+before, out.Whole && row.Whole
			used++
		}
		out.Cards = append(out.Cards, row)
	}
	if used == 0 {
		return nil
	}
	return out
}

// months returns every month with a statement or transaction, newest first.
func (l *Ledger) months() []month {
	if len(l.statements) == 0 {
		return nil
	}
	first, last := l.statements[0].Start, l.statements[0].End
	widen := func(from, to time.Time) {
		if from.Before(first) {
			first = from
		}
		if to.After(last) {
			last = to
		}
	}
	for _, s := range l.statements {
		widen(s.Start, s.End)
	}
	for _, t := range l.txns {
		widen(t.Date, t.Date)
	}
	var out []month
	for m := MonthOf(last, l.cycleDay); !m.End.Before(first); m = l.before(m) {
		out = append(out, l.month(m))
	}
	return out
}

// openOn picks the month to show first: the newest one that has ended and that
// statements reach at least half of.
func (l *Ledger) openOn(months []month) int {
	for i, m := range months {
		if !m.End.Before(l.today) {
			continue
		}
		reached := 0
		for d := m.Start; !d.After(m.End); d = d.AddDate(0, 0, 1) {
			for _, c := range l.cover {
				if c.contains(d) && c.hole(Period{d, d}) == nil {
					reached++
					break
				}
			}
		}
		if days := int(m.End.Sub(m.Start).Hours()/24) + 1; reached*2 >= days {
			return i
		}
	}
	return 0
}

// question is something only the owner can answer.
type question struct {
	Kind     string // use, card or transfer
	Key      string
	Label    string
	Account  Account // the card it is about, or the account the money left
	Cents    int64
	Count    int
	Last     time.Time
	Answered string
}

const (
	askUse      = "use"
	askCard     = "card"
	askTransfer = "transfer"
)

// questions returns what is still open and what has been answered.
func (l *Ledger) questions() (open, answered []question) {
	for _, a := range l.accounts {
		if due := l.Overdue(a); len(due) > 1 && due[len(due)-1].End.After(a.Asked) {
			open = append(open, question{Kind: askUse, Label: a.Label(), Account: a, Last: l.cover[a.ID].End})
		}
	}
	byKey := map[string]*question{}
	var order []*question
	add := func(kind, key, label string, t Txn) {
		q := byKey[key]
		if q == nil {
			a, _ := l.Account(t.AccountID)
			q = &question{Kind: kind, Key: key, Label: label, Account: a, Last: t.Date, Answered: l.answers[key]}
			byKey[key] = q
			order = append(order, q)
		}
		q.Cents += t.Cents
		q.Count++
	}
	for _, t := range l.txns {
		if t.Key != "" {
			add(askTransfer, t.Key, cmp.Or(t.Payee, "A transfer"), t)
		}
		if t.CardKey != "" && (l.answers[t.CardKey] != "" || !l.mayStillPair(t)) {
			add(askCard, t.CardKey, "A card that is not here", t)
		}
	}
	slices.SortStableFunc(order, func(a, b *question) int {
		return cmp.Or(strings.Compare(a.Kind, b.Kind), cmp.Compare(b.Cents, a.Cents))
	})
	for _, q := range order {
		if q.Answered == "" {
			open = append(open, *q)
		} else {
			answered = append(answered, *q)
		}
	}
	return open, answered
}
