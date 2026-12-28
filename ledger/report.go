package ledger

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/web"

	"app/statement"
	"app/support/money"
)

// This file turns the ledger into what the screens show. Every amount and date
// leaves here as finished text, so the browser never does arithmetic on money.

func shortDay(t time.Time) string { return t.Format("2 Jan") }
func LongDay(t time.Time) string  { return t.Format("2 Jan 2006") }

// Span is "13 May to 12 Jun 2026".
func Span(p Period) string {
	switch {
	case p.Start.Year() != p.End.Year():
		return LongDay(p.Start) + " to " + LongDay(p.End)
	case p.Start.Month() == p.End.Month():
		return p.Start.Format("2") + " to " + LongDay(p.End)
	}
	return shortDay(p.Start) + " to " + LongDay(p.End)
}

// daySpan is "20 to 24 Dec", for days whose year is clear from the page.
func daySpan(p Period) string {
	switch {
	case p.Start.Equal(p.End):
		return shortDay(p.End)
	case p.Start.Month() == p.End.Month():
		return p.Start.Format("2") + " to " + shortDay(p.End)
	}
	return shortDay(p.Start) + " to " + shortDay(p.End)
}

// ringgit is an amount for the screen, with a real minus sign.
func ringgit(cents int64) string { return strings.Replace(money.Display(cents), "-", "\u2212", 1) }

func count(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// share is a bar length in percent. Anything above zero stays visible.
func share(part, whole int64) int64 {
	if part <= 0 || whole <= 0 {
		return 0
	}
	return max(1, part*100/whole)
}

type StateView struct {
	CycleDay    int            `json:"cycleDay"`
	CycleText   string         `json:"cycleText"`
	Open        string         `json:"open"` // the month to show first
	Months      []monthView    `json:"months"`
	Years       []yearView     `json:"years"`
	Last12      *last12View    `json:"last12"`
	Cards       []cardView     `json:"cards"`
	Questions   []questionView `json:"questions"`
	Answers     []questionView `json:"answers"`
	Shops       []shopView     `json:"shops"`
	Stored      string         `json:"stored"`
	Categories  []string       `json:"categories"`
	Passwords   []PasswordView `json:"passwords"`
	KeyMissing  bool           `json:"keyMissing"`
	PasswordFor []BankView     `json:"banks"`
}

// shopView is a shop that the owner moved to another category.
type shopView struct {
	ID       int64  `json:"id"` // its latest transaction
	Name     string `json:"name"`
	Category string `json:"category"`
	Usual    string `json:"usual"` // the automatic category
}

// BankView is a bank as its statements call it, and as the owner does.
type BankView struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type yearView struct {
	Year  string `json:"year"`
	Total string `json:"total"`
}

type last12View struct {
	Total   string `json:"total"`
	Average string `json:"average"` // of complete months, or empty
	Months  int    `json:"months"`
	Full    int    `json:"full"`
}

type monthView struct {
	Ref        string           `json:"ref"`
	Name       string           `json:"name"`
	Short      string           `json:"short"` // without the year
	Year       string           `json:"year"`
	Span       string           `json:"span"`
	Total      string           `json:"total"`
	Share      int64            `json:"share"`
	Status     string           `json:"status"`
	Label      string           `json:"label"`
	Before     string           `json:"before"` // the ref of the month before it, or empty
	After      string           `json:"after"`
	Title      string           `json:"title"` // the label with more detail, where there is room
	Note       string           `json:"note"`
	Statements []needView       `json:"statements"`
	Cards      []monthCardView  `json:"cards"`
	Categories []categoryView   `json:"categories"`
	Compare    *compareView     `json:"compare"`
	Payment    *questionPointer `json:"payment"` // a payment to a card that is not here
}

type questionPointer struct {
	Key  string `json:"id"`
	Text string `json:"text"`
}

// cardRef names a card on another screen.
type cardRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Line string `json:"line"`
}

type needView struct {
	cardRef
	Text    string `json:"text"`
	Missing bool   `json:"missing"`
}

type monthCardView struct {
	cardRef
	Amount  string `json:"amount"`
	Missing bool   `json:"missing"`
	Differs bool   `json:"differs"`
}

type categoryView struct {
	Name   string `json:"name"`
	Amount string `json:"amount"`
	Share  int64  `json:"share"`
}

type compareView struct {
	With  string            `json:"with"`
	Diff  string            `json:"diff"` // "312.40 less", or "Same"
	Whole bool              `json:"whole"`
	Now   string            `json:"now"`
	Was   string            `json:"was"`
	Cards []compareCardView `json:"cards"`
}

type compareCardView struct {
	cardRef
	Diff string `json:"diff"`
	Text string `json:"text"`
}

type cardView struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	Line       string          `json:"line"`
	Own        string          `json:"own"` // the owner's name for it, or empty
	Bank       string          `json:"bank"`
	OwnBank    string          `json:"ownBank"` // the owner's name for the bank, or empty
	Printed    string          `json:"printed"` // the bank as its statements call it
	Last4      string          `json:"last4"`
	Kind       string          `json:"kind"`     // "card" or "account"
	SameBank   int             `json:"sameBank"` // how many cards are from its bank
	InUse      bool            `json:"inUse"`
	Text       string          `json:"text"`
	Missing    bool            `json:"missing"`
	Differs    bool            `json:"differs"`
	Statements []statementView `json:"statements"`
}

type statementView struct {
	ID      int64    `json:"id"`
	Span    string   `json:"span"`
	Text    string   `json:"text"`
	Differs bool     `json:"differs"`
	Shared  []string `json:"shared"` // the last digits of other cards on the same PDF
}

type questionView struct {
	Kind   string `json:"kind"`
	Key    string `json:"id"`
	Card   int64  `json:"card"`
	Line   string `json:"line"` // which card, or empty
	Label  string `json:"label"`
	Amount string `json:"amount"`
	Text   string `json:"text"`
	Answer string `json:"answer"`
}

type PasswordView struct {
	ID   int64  `json:"id"`
	Bank string `json:"bank"`
	Text string `json:"text"`
}

// NewTotal is the message after a change: what the newest month is now.
func (v StateView) NewTotal() string {
	if m, ok := v.Month(v.Open); ok {
		return m.Name + " is " + m.Total
	}
	return "Saved"
}

// Month finds a month by its ref.
func (v StateView) Month(ref string) (monthView, bool) {
	at := slices.IndexFunc(v.Months, func(m monthView) bool { return m.Ref == ref })
	if at < 0 {
		return monthView{}, false
	}
	return v.Months[at], true
}

// Card finds a card.
func (v StateView) Card(id int64) (cardView, bool) {
	at := slices.IndexFunc(v.Cards, func(c cardView) bool { return c.ID == id })
	if at < 0 {
		return cardView{}, false
	}
	return v.Cards[at], true
}

func (l *Ledger) cardRef(id int64) cardRef {
	a, _ := l.Account(id)
	return cardRef{id, a.Label(), a.Line()}
}

func signedDifference(diff int64) string {
	switch {
	case diff > 0:
		return ringgit(diff) + " more"
	case diff < 0:
		return ringgit(-diff) + " less"
	}
	return "Same"
}

func spans(periods []Period) string {
	var out []string
	for _, p := range periods {
		out = append(out, Span(p))
	}
	return strings.Join(out, ", ")
}

// shops lists the owner's own choices, in order of name.
func (l *Ledger) shops() []shopView {
	out, seen := []shopView{}, map[string]bool{}
	for _, t := range l.txns {
		if key := ShopKey(t.Description); t.Chosen && !seen[key] {
			seen[key] = true
			out = append(out, shopView{t.ID, t.Description, t.Category, Categorise(t.Description)})
		}
	}
	slices.SortFunc(out, func(a, b shopView) int { return cmp.Compare(strings.ToUpper(a.Name), strings.ToUpper(b.Name)) })
	return out
}

func (l *Ledger) view() StateView {
	months := l.months()
	v := StateView{CycleDay: l.cycleDay, Months: []monthView{}, Years: []yearView{}, Cards: []cardView{},
		Questions: []questionView{}, Answers: []questionView{}, Shops: l.shops(), Categories: CategoryNames, Passwords: []PasswordView{}, PasswordFor: []BankView{}}
	example := MonthOf(l.today, l.cycleDay)
	if len(months) > 0 {
		example = months[l.openOn(months)].Period
		v.Open = ref(example)
	}
	v.Stored = count(len(l.statements), "statement") + ", " + count(len(l.txns), "transaction")
	v.CycleText = monthName(example) + " is " + Span(example)

	var tallest, total, fullTotal int64
	years := map[string]int64{}
	recent := last12View{}
	for i, m := range months {
		tallest = max(tallest, m.Cents)
		years[m.End.Format("2006")] += m.Cents
		if i < 12 {
			recent.Months++
			total += m.Cents
			if m.Status == statusFull {
				recent.Full++
				fullTotal += m.Cents
			}
		}
	}
	for _, m := range months {
		v.Months = append(v.Months, l.monthView(m, tallest))
		if y := m.End.Format("2006"); len(v.Years) == 0 || v.Years[len(v.Years)-1].Year != y {
			v.Years = append(v.Years, yearView{y, ringgit(years[y])})
		}
	}
	if recent.Months > 0 {
		recent.Total = ringgit(total)
		if n := int64(recent.Full); n > 0 {
			recent.Average = ringgit((fullTotal + n/2) / n)
		}
		v.Last12 = &recent
	}
	for _, a := range l.accounts {
		v.Cards = append(v.Cards, l.cardView(a))
		if b := (BankView{a.Bank, a.BankLabel()}); a.Bank != statement.UnknownBank && !slices.Contains(v.PasswordFor, b) {
			v.PasswordFor = append(v.PasswordFor, b)
		}
	}
	for i := range v.Months { // the newest comes first
		if i > 0 {
			v.Months[i].After = v.Months[i-1].Ref
		}
		if i+1 < len(v.Months) {
			v.Months[i].Before = v.Months[i+1].Ref
		}
	}
	open, answered := l.questions()
	for _, q := range open {
		v.Questions = append(v.Questions, l.questionView(q))
	}
	for _, q := range answered {
		v.Answers = append(v.Answers, l.questionView(q))
	}
	return v
}

func (l *Ledger) monthView(m month, tallest int64) monthView {
	v := monthView{Ref: ref(m.Period), Name: monthName(m.Period), Short: m.End.Format("January"), Year: m.End.Format("2006"),
		Span: Span(m.Period), Total: ringgit(m.Cents), Share: share(m.Cents, tallest), Status: m.Status,
		Statements: []needView{}, Cards: []monthCardView{}, Categories: []categoryView{}}
	missing := 0
	differs := map[int64]bool{}
	for _, s := range m.Unverified {
		for _, id := range s.Cards {
			differs[id] = true
		}
	}
	for _, c := range m.Cards {
		row := monthCardView{cardRef: l.cardRef(c.ID), Amount: ringgit(c.Cents), Differs: differs[c.ID]}
		start := l.cover[c.ID].Start
		switch {
		case len(c.Missing) > 0:
			missing += len(c.Missing)
			row.Missing = true
			v.Statements = append(v.Statements, needView{l.cardRef(c.ID), "Add " + spans(c.Missing), true})
		case start.After(m.Start.AddDate(0, 0, coverSlip)):
			v.Statements = append(v.Statements, needView{l.cardRef(c.ID), "First statement starts " + LongDay(start), m.First != nil && m.First.ID == c.ID})
		case !c.In:
			v.Statements = append(v.Statements, needView{l.cardRef(c.ID), daySpan(c.open(m.Period)) + " comes on the next statement, around " + shortDay(c.Final), false})
		default:
			v.Statements = append(v.Statements, needView{l.cardRef(c.ID), "All in", false})
		}
		if c.None && c.Cents == 0 {
			row.Amount = ""
		}
		v.Cards = append(v.Cards, row)
	}
	slices.SortStableFunc(v.Statements, func(a, b needView) int { return cmp.Compare(btoi(b.Missing), btoi(a.Missing)) })
	var top int64
	for _, c := range m.Categories {
		top = max(top, c.Cents)
	}
	for _, c := range m.Categories {
		v.Categories = append(v.Categories, categoryView{c.Name, ringgit(c.Cents), share(c.Cents, top)})
	}
	switch m.Status {
	case statusFull:
		v.Label, v.Note = "Complete", count(len(m.Cards), "card")
	case statusWaiting:
		v.Label, v.Title = "So far", daySpan(m.Open)+" not in yet"
		v.Note = "Next statements, by " + shortDay(m.Final)
	case statusMissing:
		v.Label = "Statement missing"
		switch {
		case missing > 1:
			v.Label = count(missing, "statement") + " missing"
		case m.Unpaid != nil:
			v.Label = "Card missing"
			v.Payment = &questionPointer{m.Unpaid.CardKey, ringgit(m.Unpaid.Cents) + " paid on " + shortDay(m.Unpaid.Date)}
		}
	default:
		v.Label = "No statement"
	}
	v.Title = cmp.Or(v.Title, v.Label)
	if c := m.Compare; c != nil {
		v.Compare = &compareView{With: monthName(c.With), Diff: signedDifference(c.Now - c.Was), Whole: c.Whole, Now: ringgit(c.Now), Was: ringgit(c.Was)}
		for _, row := range c.Cards {
			r := compareCardView{cardRef: l.cardRef(row.ID), Text: row.Out}
			if row.Out == "" {
				r.Diff = signedDifference(row.Diff)
				r.Text = Span(row.Now) + ", against " + Span(row.Was)
				if row.Whole {
					r.Text = "Whole month"
				}
			}
			v.Compare.Cards = append(v.Compare.Cards, r)
		}
	}
	return v
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (l *Ledger) cardView(a Account) cardView {
	c := l.cover[a.ID]
	v := cardView{ID: a.ID, Name: a.Label(), Line: a.Line(), Own: a.Name, Bank: a.BankLabel(), OwnBank: a.BankName, Printed: a.Bank, Last4: a.Last4, Kind: "card", InUse: a.Closed.IsZero(), Statements: []statementView{}}
	if a.Type == statement.Debit {
		v.Kind = "account"
	}
	for _, other := range l.accounts {
		if other.Bank == a.Bank {
			v.SameBank++
		}
	}
	missing := append(slices.Clone(c.holes), l.Overdue(a)...)
	switch {
	case !v.InUse:
		v.Text = "Not in use since " + LongDay(a.Closed)
	case len(missing) > 0:
		v.Missing = true
		v.Text = "Missing " + spans(missing[len(missing)-1:])
		if len(missing) > 1 {
			v.Text = count(len(missing), "statement") + " missing"
		}
	default:
		v.Text = "Up to date, to " + LongDay(c.End)
	}
	for _, s := range l.statements {
		if !slices.Contains(s.Cards, a.ID) {
			continue
		}
		row := statementView{ID: s.ID, Span: Span(Period{s.Start, s.End}), Text: count(s.Rows, "transaction"), Differs: !s.Verified, Shared: []string{}}
		for _, id := range s.Cards {
			if id != a.ID {
				other, _ := l.Account(id)
				row.Shared = append(row.Shared, other.Last4)
			}
		}
		v.Differs = v.Differs || row.Differs
		v.Statements = append(v.Statements, row)
	}
	return v
}

func (l *Ledger) questionView(q question) questionView {
	v := questionView{Kind: q.Kind, Key: q.Key, Card: q.Account.ID, Label: q.Label, Answer: q.Answered}
	if a, ok := l.Account(q.Account.ID); ok {
		v.Line = a.Line()
	}
	if q.Kind == askUse {
		v.Text = "Last statement ended " + LongDay(q.Last)
		return v
	}
	v.Amount = ringgit(q.Cents)
	v.Text = LongDay(q.Last)
	if q.Count > 1 {
		v.Text = count(q.Count, "time") + ", last " + LongDay(q.Last)
	}
	return v
}

type TransactionsView struct {
	Total string            `json:"total"`
	Rows  []TransactionView `json:"rows"`
	Next  string            `json:"next"` // asks for the next page. Empty on the last one
	Out   int               `json:"out"`  // how many are not counted
}

type TransactionView struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Day    string `json:"day"`
	Card   string `json:"card"`
	Text   string `json:"text"`
	Amount string `json:"amount"`
	Group  string `json:"group"` // its category, empty when it is not counted
	Own    string `json:"own"`   // the category the owner chose for this shop, or empty
}

const pageSize = 50

var errCursor error = &web.Error{Status: http.StatusBadRequest, Message: "That page could not be read"}

// cursor is the last transaction of the page before. A page starts after it, so
// nothing is repeated or skipped when statements are added in between.
type cursor struct {
	Date time.Time
	ID   int64
}

func (c cursor) String() string {
	return c.Date.Format(time.DateOnly) + "." + strconv.FormatInt(c.ID, 10)
}

func ParseCursor(text string) (cursor, error) {
	if text == "" {
		return cursor{}, nil
	}
	day, id, _ := strings.Cut(text, ".")
	date, err1 := time.Parse(time.DateOnly, day)
	n, err2 := strconv.ParseInt(id, 10, 64)
	if err1 != nil || err2 != nil {
		return cursor{}, errCursor
	}
	return cursor{date, n}, nil
}

// reached tells whether t was on an earlier page. The newest day comes first.
func (c cursor) reached(t Txn) bool {
	return c.ID != 0 && (t.Date.After(c.Date) || t.Date.Equal(c.Date) && t.ID <= c.ID)
}

// leftOut names the kinds that are not counted as spent.
var leftOut = map[string]string{kindIncome: "Money in", kindCardPayment: "Card payment", kindOwnTransfer: "Own transfer"}

type TransactionsQuery struct {
	Month    Period
	Card     int64  // 0 is every card
	Category string // empty is every category
	Out      bool   // the ones that are not counted
	After    cursor
}

// transactions lists one page of a month. The total is always of the whole list.
func (l *Ledger) Transactions(q TransactionsQuery) TransactionsView {
	v := TransactionsView{Rows: []TransactionView{}}
	names := map[int64]string{}
	for _, a := range l.accounts {
		names[a.ID] = a.Label()
	}
	var total int64
	var last cursor
	for _, t := range l.during(q.Month) {
		if q.Card != 0 && t.AccountID != q.Card {
			continue
		}
		cents := effect(t)
		out := cents == 0
		if q.Category != "" && (out || t.Category != q.Category) {
			continue
		}
		total += cents
		if out {
			v.Out++
		}
		if out != q.Out || q.After.reached(t) || v.Next != "" {
			continue
		}
		if len(v.Rows) == pageSize {
			v.Next = last.String()
			continue
		}
		last = cursor{t.Date, t.ID}
		row := TransactionView{ID: t.ID, Group: t.Category, Title: t.Description, Day: shortDay(t.Date), Card: names[t.AccountID], Text: t.Category, Amount: ringgit(cents)}
		if t.Chosen {
			row.Own = t.Category
		}
		switch {
		case out:
			row.Amount, row.Group = ringgit(t.Cents), ""
			row.Text = leftOut[t.Kind]
		case t.Kind == kindRefund:
			row.Text = "Refund"
		}
		v.Rows = append(v.Rows, row)
	}
	v.Total = ringgit(total)
	return v
}
