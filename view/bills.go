package view

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/date"

	"app/bills"
	"app/book"
	"app/cycle"
	"app/models"
	"app/support/money"
	"app/support/words"
)

// amount is nil when it is not known.
func amount(cents *int64) *string {
	if cents == nil {
		return nil
	}
	return new(money.Display(*cents))
}

func cycleNow(s *book.State) CycleNow {
	return CycleNow{Day: s.Day, Span: words.Span(s.Today, s.Cycle), Until: words.Day(s.Today, s.Cycle.End)}
}

// placed is a row with the day that decides its order.
type placed struct {
	BillRow
	at   date.Date
	bill bills.Bill
}

// groups is every bill in its place. What is done in this cycle is in ahead too, with
// its next date: the end of a cycle must never hide a bill that is due the day after.
type groups struct{ overdue, next, ahead, done, ended []placed }

func place(s *book.State) groups {
	var g groups
	for _, b := range s.Bills {
		p, list := placeOne(s, b, &g)
		*list = append(*list, p)
		if next, ok := b.Coming(); ok && list == &g.done {
			g.ahead = append(g.ahead, ahead(s, b, next))
		}
	}
	byDay := func(a, b placed) int {
		return cmp.Or(b.at.DaysUntil(a.at), bills.ByName(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	}
	for _, list := range [][]placed{g.overdue, g.next, g.ahead} {
		slices.SortFunc(list, byDay)
	}
	newest := func(a, b placed) int {
		return cmp.Or(a.at.DaysUntil(b.at), bills.ByName(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	}
	slices.SortFunc(g.done, newest)
	slices.SortFunc(g.ended, newest)
	return g
}

func placeOne(s *book.State, b bills.Bill, g *groups) (placed, *[]placed) {
	switch b.Group(s.Cycle) {
	case bills.GroupToPay:
		p := toPay(s, b)
		if p.Overdue {
			return p, &g.overdue
		}
		return p, &g.next
	case bills.GroupLater:
		next, _ := b.Coming()
		return ahead(s, b, next), &g.ahead
	case bills.GroupPaid:
		return paid(s, b), &g.done
	case bills.GroupByItself:
		if past, ok := pastIn(b, s.Cycle); ok {
			return byItself(s, b, past), &g.done
		}
		if next, ok := b.Coming(); ok {
			return ahead(s, b, next), &g.ahead
		}
		if all := b.Past(); len(all) > 0 {
			return byItself(s, b, all[0]), &g.done
		}
	}
	return ended(s, b), &g.ended
}

func row(b bills.Bill) BillRow {
	return BillRow{ID: b.ID, Name: b.Name, Subscription: b.Subscription, Repeats: repeats(b.Bill), Amount: amount(b.AmountCents)}
}

func repeats(b models.Bill) string {
	if bills.Once(b) {
		return "Once"
	}
	every, unit := b.RepeatEvery, string(b.RepeatUnit)
	if b.RepeatUnit == models.Month && every%12 == 0 {
		every, unit = every/12, "year"
	}
	text := map[string]string{"day": "Daily", "week": "Weekly", "month": "Monthly", "year": "Yearly"}[unit]
	if every > 1 {
		text = "Every " + words.Count(every, unit)
	}
	if days := bills.Days(b); len(days) > 0 {
		text += ", " + words.And(days)
	}
	return text
}

// weekend is what happens to a date on a Saturday or a Sunday, when something does.
func weekend(b models.Bill) string {
	switch b.Weekend {
	case models.BeforeWeekend:
		return "On a weekend, the Friday before"
	case models.AfterWeekend:
		return "On a weekend, the Monday after"
	}
	return ""
}

func toPay(s *book.State, b bills.Bill) placed {
	waiting, overdue := b.ToTick(s.Cycle.End), b.Overdue()
	p := placed{row(b), waiting[0].On, b}
	p.Amount, p.Tick, p.Tile = amount(waiting[0].Cents), tick(s, b), tile(s.Today, waiting[0].On)
	switch {
	case len(overdue) == 0:
		p.When, p.Date, p.Day = soon(s.Today, waiting[0].On)
		return p
	case len(overdue) == 1:
		p.When = "Overdue, " + words.Day(s.Today, overdue[0].On)
	default:
		p.When = strconv.Itoa(len(overdue)) + " unpaid since " + words.Day(s.Today, overdue[0].On)
	}
	p.Overdue = true
	p.Also, p.AlsoDay = also(s.Today, waiting[len(overdue):])
	return p
}

// also names what else is due in this cycle, for a bill that is overdue.
func also(today date.Date, dates []bills.Date) (text, day string) {
	if len(dates) == 0 {
		return "", ""
	}
	day = "Also due " + words.Day(today, dates[0].On)
	if len(dates) > 1 {
		day += " and " + strconv.Itoa(len(dates)-1) + " more"
		return day, day
	}
	if dates[0].Cents == nil {
		return day, day
	}
	return day + ", " + words.MYR(*dates[0].Cents), day
}

func soon(today, d date.Date) (when, long, short string) {
	return words.Away(today, d), words.Weekday(today, d), words.Day(today, d)
}

func tile(today, d date.Date) *Tile {
	t := &Tile{Month: d.Format("Jan"), Day: d.Format("2")}
	if today.DaysUntil(d) <= 31 {
		t.Week = d.Format("Mon")
	}
	return t
}

// ahead is the next date of a bill that has nothing to pay in this cycle. One that he
// ticks himself can be ticked early.
func ahead(s *book.State, b bills.Bill, next bills.Date) placed {
	p := placed{row(b), next.On, b}
	p.When, p.Date, p.Day = soon(s.Today, next.On)
	p.Tile, p.Tick = tile(s.Today, next.On), tick(s, b)
	p.ByItself, p.Soon = p.Tick == nil, !next.On.After(s.Today.AddDays(near))
	return p
}

func paid(s *book.State, b bills.Bill) placed {
	latest, _ := b.Latest(s.Cycle)
	p := placed{row(b), cycle.DayOf(*latest.TickedAt), b}
	p.Amount, p.Undo = amount(latest.Cents), undoTick(b, latest)
	p.Date = paidText(s.Today, latest)
	p.Day = p.Date
	return p
}

func byItself(s *book.State, b bills.Bill, d bills.Date) placed {
	p := placed{row(b), d.On, b}
	p.Amount, p.Date = amount(d.Cents), paidText(s.Today, d)
	p.Day, p.NotPaid, p.Undo = p.Date, notPaid(b, d), undoTick(b, d)
	return p
}

func ended(s *book.State, b bills.Bill) placed {
	p := placed{row(b), s.Today, b}
	if b.EndsOn != nil {
		p.at, p.Date = *b.EndsOn, endText(s.Today, *b.EndsOn)
	}
	p.Day = p.Date
	return p
}

func endText(today, end date.Date) string {
	if end.Before(today) {
		return "Ended " + words.Day(today, end)
	}
	return "Ends " + words.Day(today, end)
}

// paidText is how a date that is past was paid.
func paidText(today date.Date, d bills.Date) string {
	day := d.On
	if d.PaidOn != nil {
		day = *d.PaidOn
	}
	if d.Status == bills.Assumed {
		return "Assumed paid " + words.Lower(today, day)
	}
	return "Paid " + words.Lower(today, day)
}

// pastIn is the newest payment for a due date in a cycle.
func pastIn(b bills.Bill, c cycle.Cycle) (bills.Date, bool) {
	past := b.Past()
	if i := slices.IndexFunc(past, func(d bills.Date) bool { return c.Holds(d.On) }); i >= 0 {
		return past[i], true
	}
	return bills.Date{}, false
}

func billURL(id int64) string { return "/bills/" + strconv.FormatInt(id, 10) }

func dueURL(b bills.Bill, d bills.Date) string { return billURL(b.ID) + "/dues/" + d.On.String() }

func undoTick(b bills.Bill, d bills.Date) *Change {
	if d.Status != bills.Paid || d.Batch == "" {
		return nil
	}
	return &Change{Method: "delete", URL: billURL(b.ID) + "/ticks/" + d.Batch}
}

func notPaid(b bills.Bill, d bills.Date) *Change {
	if d.Status != bills.Assumed {
		return nil
	}
	return &Change{Method: "post", URL: dueURL(b, d) + "/not-paid"}
}

// tick is what a press on a bill marks paid: the oldest date that waits, or every
// overdue one when there are several. A bill with nothing to pay in this cycle can be
// ticked early.
func tick(s *book.State, b bills.Bill) *Tick {
	dates := b.Overdue()
	if len(dates) < 2 {
		dates = b.ToTick(s.Cycle.End)
		if len(dates) == 0 {
			next, ok := b.Coming()
			if !ok || !next.NeedsTick {
				return nil
			}
			dates = []bills.Date{next}
		}
		dates = dates[:1]
	}
	t := &Tick{Kind: "one", Early: dates[0].On.After(s.Cycle.End), Dates: tickDates(s.Today, b, dates), Last: last(b, dates)}
	switch {
	case len(dates) > 1:
		t.Kind = "many"
	case dates[0].Cents == nil:
		t.Kind = "ask"
	}
	return t
}

func tickDates(today date.Date, b bills.Bill, dates []bills.Date) []TickDate {
	out := make([]TickDate, len(dates))
	for i, d := range dates {
		out[i] = TickDate{Bill: b.ID, Due: d.On.String(), Label: words.Day(today, d.On)}
		if d.Cents != nil {
			out[i].Amount = money.Display(*d.Cents)
		}
	}
	return out
}

// last is the amount of the newest payment that has one. It is a hint for a date
// without an amount, and is never saved or added up.
func last(b bills.Bill, dates []bills.Date) string {
	if !slices.ContainsFunc(dates, func(d bills.Date) bool { return d.Cents == nil }) {
		return ""
	}
	for _, d := range b.Past() {
		if d.Cents != nil {
			return money.Display(*d.Cents)
		}
	}
	return ""
}

// near is how many days ahead a bill is coming up soon. When this cycle is clear, the
// count is about these days.
const near = 7

// window is what the count and its money are about: this cycle or, once nothing is left
// in it, the bills that are due in the days right after it.
func window(s *book.State) (total bills.Total, after bool) {
	total = bills.Sum(s.Bills, s.Cycle)
	end := s.Today.AddDays(near)
	if total.Bills > 0 || !end.After(s.Cycle.End) {
		return total, false
	}
	total = bills.Sum(s.Bills, cycle.Cycle{Start: s.Cycle.Start, End: end})
	return total, total.Bills > 0
}

func hero(s *book.State) Hero {
	h := Hero{Kind: "none", Digits: 1, Mood: Calm, Words: [2]string{"No bills yet", "Add the first one"}}
	if len(s.Bills) == 0 {
		return h
	}
	total, after := window(s)
	until := "until " + words.Day(s.Today, s.Cycle.End)
	h.Count, h.Digits = total.Bills, digits(s, total.Bills)
	switch {
	case after:
		h.Kind, h.Words = "soon", [2]string{"bills due", "soon"}
		if total.Bills == 1 {
			h.Words[0] = "bill due"
		}
		if next, ok := nextToTick(s); ok {
			h.Lead, h.Line = words.Away(s.Today, next), words.Weekday(s.Today, next)
		}
	case total.Bills > 0:
		h.Kind, h.Words, h.Line = "left", [2]string{"bills left", "to pay"}, until
		if total.Bills == 1 {
			h.Words[0] = "bill left"
		}
		if total.Overdue > 0 {
			h.Mood, h.Lead = More, strconv.Itoa(total.Overdue)+" overdue"
		} else if slices.ContainsFunc(s.Bills, bills.Bill.Caught) {
			h.Lead = "None overdue"
		}
	case slices.ContainsFunc(s.Bills, func(b bills.Bill) bool { return b.Pays == models.ByTick && isActive(s, b) }):
		h.Kind, h.Mood, h.Words, h.Line = "nothing", Less, [2]string{"Nothing left", "to pay"}, until
		if next, ok := nextToTick(s); ok {
			h.Line = "Next: " + words.Day(s.Today, next)
		}
	default:
		h.Kind, h.Mood, h.Words = "auto", Less, [2]string{"Nothing", "to tick"}
		if slices.ContainsFunc(s.Bills, func(b bills.Bill) bool { return isActive(s, b) }) {
			h.Line = "Your bills pay themselves"
		}
	}
	return h
}

func isActive(s *book.State, b bills.Bill) bool { return b.Group(s.Cycle) != bills.GroupEnded }

// digits is how long the count can get when he takes back what he ticked.
func digits(s *book.State, count int) int {
	for _, b := range s.Bills {
		if b.Group(s.Cycle) != bills.GroupPaid {
			continue
		}
		if d, _ := b.Latest(s.Cycle); !d.On.After(s.Cycle.End) {
			count++
		}
	}
	return len(strconv.Itoa(count))
}

func nextToTick(s *book.State) (date.Date, bool) {
	var first date.Date
	for _, b := range s.Bills {
		if b.Pays != models.ByTick {
			continue
		}
		if next, ok := b.Coming(); ok && (first.IsZero() || next.On.Before(first)) {
			first = next.On
		}
	}
	return first, !first.IsZero()
}

func left(s *book.State) Left {
	total, _ := window(s)
	out := Left{Vary: words.Vary(total.Vary, total.Known)}
	if total.Known {
		out.Sum = new(money.Display(total.Cents))
	}
	return out
}

// catchUp is for two or more overdue bills. One alone has its own tick.
func catchUp(s *book.State, overdue []placed) *CatchUp {
	if len(overdue) < 2 {
		return nil
	}
	c := &CatchUp{Bills: len(overdue), Groups: make([]CatchUpGroup, len(overdue))}
	for i, p := range overdue {
		dates := p.bill.Overdue()
		c.Payments += len(dates)
		c.Groups[i] = CatchUpGroup{Bill: p.ID, Name: p.Name, Last: last(p.bill, dates), Dates: tickDates(s.Today, p.bill, dates)}
	}
	return c
}

func rows(list []placed) []BillRow {
	out := make([]BillRow, len(list))
	for i, p := range list {
		out[i] = p.BillRow
	}
	return out
}

// Bills is the list of every bill, and it stands beside a bill or its form too.
func Bills(s *book.State) BillsList {
	g := place(s)
	return BillsList{
		Hero: hero(s), Left: left(s), Cycle: cycleNow(s), Overdue: rows(g.overdue), CatchUp: catchUp(s, g.overdue),
		Next: rows(g.next), Ahead: rows(g.ahead), Done: rows(g.done), Ended: rows(g.ended),
	}
}

// Bill is one bill, by itself.
func Bill(s *book.State, b bills.Bill) BillPage {
	p, _ := placeOne(s, b, &groups{})
	past := b.Past()
	page := BillPage{Row: p.BillRow, Stage: billStage(s, b), Payments: make([]Payment, len(past)), HowPaid: "I tick it", Weekend: weekend(b.Bill), Ended: !isActive(s, b), Note: note(b.Note)}
	if b.Pays == models.Itself {
		page.HowPaid = "Pays by itself"
	}
	if b.EndsOn != nil && !b.EndsOn.Before(s.Today) {
		page.Ends = endText(s.Today, *b.EndsOn)
	}
	batches := map[string]int{}
	for _, d := range past {
		batches[d.Batch]++
	}
	for i, d := range past {
		page.Payments[i] = Payment{Due: d.On.String(), Label: "Due " + words.Day(s.Today, d.On), Text: paidText(s.Today, d), Amount: amount(d.Cents),
			PaidOn: d.On.String(), CorrectURL: dueURL(b, d), NotPaid: notPaid(b, d)}
		if d.PaidOn != nil {
			page.Payments[i].PaidOn = d.PaidOn.String()
		}
		if undo := undoTick(b, d); undo != nil {
			page.Payments[i].Undo = &PaymentUndo{Change: *undo, Payments: batches[d.Batch]}
		}
	}
	return page
}

func billStage(s *book.State, b bills.Bill) BillStage {
	next, hasNext := b.Coming()
	st := BillStage{Mood: Calm, Tick: tick(s, b), UndoNotPaid: undoNotPaid(b, s.Cycle)}
	past, assumed := pastIn(b, s.Cycle)
	overdue := b.Overdue()
	if waiting := b.ToTick(s.Cycle.End); len(overdue) == 0 && len(waiting) > 0 {
		next, hasNext = waiting[0], true // it can be after the end of the bill, which Coming does not see
	}
	switch {
	case len(overdue) > 0:
		st.Mood = More
		overdueStage(s, &st, overdue)
	case hasNext && (next.NeedsTick || !assumed):
		st.Top, st.Big, st.Line = "Next, "+words.Weekday(s.Today, next.On), words.Away(s.Today, next.On), sum(next.Cents)
		if !next.NeedsTick {
			st.Line += ". Pays by itself"
		}
		return st
	case !isActive(s, b):
		st.Top, st.Big = "Ended", "Ended"
		if b.EndsOn != nil {
			st.Top = endText(s.Today, *b.EndsOn)
		}
		if all := b.Past(); len(all) > 0 {
			st.Line = "Last due " + words.Day(s.Today, all[0].On)
		}
		return st
	case !hasNext && len(b.Past()) == 0:
		st.Top, st.Big = endText(s.Today, *b.EndsOn), "Nothing due" // it ends before its first date
		return st
	default:
		paidStage(s, b, &st, past, assumed)
	}
	if hasNext {
		st.Line += ". Next " + words.Weekday(s.Today, next.On)
	}
	return st
}

func overdueStage(s *book.State, st *BillStage, overdue []bills.Date) {
	first := overdue[0]
	if len(overdue) == 1 {
		st.Top, st.Big, st.Line = "Due "+words.Weekday(s.Today, first.On), "Overdue", sum(first.Cents)
		return
	}
	st.Top, st.Big = "Overdue", strconv.Itoa(len(overdue))+" unpaid"
	if len(overdue) > 3 {
		st.Line = words.Day(s.Today, first.On) + " to " + words.Day(s.Today, overdue[len(overdue)-1].On)
		return
	}
	days := make([]string, len(overdue))
	for i, d := range overdue {
		days[i] = words.Day(s.Today, d.On)
	}
	st.Line = words.And(days)
}

// paidStage is a bill whose date in this cycle is paid, or assumed to be.
func paidStage(s *book.State, b bills.Bill, st *BillStage, past bills.Date, ok bool) {
	if !ok {
		past, _ = b.Latest(s.Cycle) // ticked early
	}
	if past.On.IsZero() {
		past = b.Past()[0]
	}
	st.Line = sum(past.Cents)
	if past.Status == bills.Assumed {
		st.Top, st.Big, st.NotPaid = words.Weekday(s.Today, past.On), "Assumed paid", notPaid(b, past)
		return
	}
	st.Top, st.Big = "Due "+words.Weekday(s.Today, past.On), "Paid"
	st.Line += ". " + paidText(s.Today, past)
}

func sum(cents *int64) string {
	if cents == nil {
		return "The amount varies"
	}
	return words.MYR(*cents)
}

// undoNotPaid takes back "Not paid?" for the oldest date that still waits.
func undoNotPaid(b bills.Bill, c cycle.Cycle) *Change {
	for _, d := range b.ToTick(c.End) {
		if d.ByItself {
			return &Change{Method: "delete", URL: dueURL(b, d) + "/not-paid"}
		}
	}
	return nil
}

// BillFormOf is an empty form, or the one of a bill.
func BillFormOf(s *book.State, b *bills.Bill) BillForm {
	first, last := bills.DueRange(s.Today)
	f := BillForm{DueMin: first.String(), DueMax: last.String(), Today: s.Today.String()}
	f.Fields = bills.Fields{Repeat: "month", Every: "1", On: []string{}, Weekend: string(models.KeepWeekend), Pays: models.ByTick}
	if b == nil {
		if len(s.Bills) > 0 {
			f.Saved = Saved(s)
		}
		return f
	}
	due := b.FormDue()
	if due.Before(first) {
		f.DueMin = due.String()
	}
	f.ID, f.DueWas = &b.ID, due.String()
	f.Fields = bills.Fields{Name: b.Name, Due: f.DueWas, Pays: b.Pays, Subscription: b.Subscription}
	f.Fields.RepeatOf(b.Bill)
	if b.AmountCents != nil {
		f.Fields.Amount = money.Display(*b.AmountCents)
	}
	if b.EndsOn != nil && !bills.Once(b.Bill) {
		f.Fields.Ends = b.EndsOn.String()
	}
	if b.Note != nil {
		f.Fields.Note = *b.Note
	}
	f.Deletes = b.Name
	if n := len(b.Past()); n > 0 {
		f.Deletes += " and " + words.Count(n, "past payment")
	}
	return f
}

// Saved is how many bills there are.
func Saved(s *book.State) string { return words.Count(len(s.Bills), "bill") + " saved" }

// upcoming is the first dates that a form gives, and the last one when it ends.
func upcoming(s *book.State, b *bills.Bill, f bills.Form) (first, last string) {
	const shown = 4
	planned, from, ok := bills.Planned(s.Today, b, f)
	if !ok {
		return "", ""
	}
	var days []string
	for d, more := bills.Next(planned, from); more && len(days) < shown; d, more = bills.Next(planned, d.AddDays(1)) {
		days = append(days, words.Weekday(s.Today, d))
	}
	if planned.EndsOn != nil && len(days) == shown {
		last = words.Day(s.Today, bills.Last(planned))
	}
	return strings.Join(days, ", "), last
}

// BillHintOf says what a form will do when it is saved. It is empty while a value cannot
// be read.
func BillHintOf(s *book.State, b *bills.Bill, f bills.Form) BillHint {
	var h BillHint
	due, err := date.Parse(f.Due)
	first, end := bills.DueRange(s.Today)
	if err != nil || due.Before(first) && f.Due != f.DueWas || due.After(end) {
		return h
	}
	if b != nil {
		switch n := b.Replaces(f); n {
		case 0:
		case 1:
			h.Replaces = "1 overdue date goes away when you save"
		default:
			h.Replaces = strconv.Itoa(n) + " overdue dates go away when you save"
		}
	}
	h.Dates, h.Last = upcoming(s, b, f)
	if !due.Before(s.Today) {
		return h
	}
	since := "since " + words.Day(s.Today, due)
	if f.Pays == models.Itself {
		h.Text = "Assumed paid " + since
		return h
	}
	h.Flag, h.Text = "Overdue", since+". Paid it? Enter the next date."
	return h
}
