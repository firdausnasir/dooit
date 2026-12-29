package view

import (
	"go.laravel.com/date"

	"app/book"
	"app/cycle"
	"app/models"
	"app/pools"
	"app/support/words"
)

// few is how many bills and how many pools Home shows. The rest is on Bills and Pools.
const few = 5

// HomeFirst takes the place of Home while there is no bill and no pool.
func HomeFirst(s *book.State) CycleNow { return cycleNow(s) }

func Home(s *book.State) HomePage {
	g := place(s)
	n := min(few, len(g.next))
	for n > 0 && n < len(g.next) && g.next[n].at == g.next[n-1].at {
		n++ // the ones on the same day as the fifth
	}
	return HomePage{
		Hero: hero(s), Left: left(s), Cycle: cycleNow(s), Overdue: rows(g.overdue), CatchUp: catchUp(s, g.overdue),
		Next: rows(g.next[:n]), More: len(g.next) - n, Savings: savings(s), Auto: autoSum(s),
	}
}

func savings(s *book.State) Savings {
	if len(s.Pools) == 0 {
		return Savings{Kind: "empty", Rows: []PoolRow{}}
	}
	ask, others, _ := pools.Order(s.Pools)
	shown := ask[:min(few, len(ask))]
	out := Savings{Kind: "quiet", Total: total(ask), Pools: len(ask), Rows: poolRows(s, shown), More: len(ask) + len(others) - len(shown)}
	if len(ask) > 0 {
		out.Kind = "ask"
		return out
	}
	for _, p := range others {
		if p.Suggests() || p.State == pools.Reached && p.ByOn != nil {
			out.Kind = "done"
		}
	}
	return out
}

// autoSum counts the bills that pay by themselves, and how many of them are assumed
// paid in this cycle.
func autoSum(s *book.State) *AutoSum {
	var sum AutoSum
	for _, b := range s.Bills {
		if b.Pays != models.Itself || !isActive(s, b) {
			continue
		}
		sum.All++
		if _, ok := pastIn(b, s.Cycle); ok {
			sum.Assumed++
		}
	}
	if sum.All == 0 {
		return nil
	}
	return &sum
}

// Passkeys never holds more than a name and a day: the page is kept on the device.
func Passkeys(today date.Date, saved []models.Passkey) []Passkey {
	keys := make([]Passkey, len(saved))
	for i, k := range saved {
		keys[i] = Passkey{ID: k.ID, Name: k.Name, Added: words.Day(today, cycle.DayOf(k.CreatedAt))}
	}
	return keys
}

// Settings has the dates of the current cycle for each day it could start on.
func Settings(s *book.State) SettingsPage {
	page := SettingsPage{Cycle: cycleNow(s), Days: make([]StartDay, 31)}
	for i := range page.Days {
		page.Days[i] = StartDay{Day: i + 1, Span: words.Span(s.Today, cycle.Of(i+1, s.Today))}
	}
	return page
}
