package view

import (
	"go.laravel.com/date"

	"app/book"
	"app/cycle"
	"app/models"
	"app/pools"
	"app/support/words"
)

// few is how many pools stand under the bills. The rest is on Pools.
const few = 5

// First takes the place of the bills while there is no bill and no pool.
func First(s *book.State) CycleNow { return cycleNow(s) }

// SavingsOf is what stands under the bills: the pools that ask for something.
func SavingsOf(s *book.State) Savings {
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
