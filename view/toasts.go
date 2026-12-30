package view

import (
	"cmp"
	"strconv"

	"go.laravel.com/date"

	"app/bills"
	"app/book"
	"app/models"
	"app/pools"
	"app/support/words"
)

// BillSaved says how many bills there are when s is given, which is after a new one.
func BillSaved(name string, s *book.State) Toast {
	t := Toast{Strong: name, Text: " is saved."}
	if s != nil {
		t.Small = Saved(s)
	}
	return t
}

func PoolSaved(name string) Toast { return Toast{Strong: name, Text: " is saved."} }
func Deleted(name string) Toast   { return Toast{Strong: name, Text: " is deleted."} }

// Ticked is after one press, whether it marked one date paid or many.
func Ticked(s *book.State, done bills.Done) Toast {
	undo := &Change{Method: "delete", URL: "/ticks/" + done.Batch}
	if done.Payments == 1 {
		amount := "No amount"
		if done.Cents != nil {
			amount = words.MYR(*done.Cents)
		}
		return Toast{done.Bill, " is paid.", amount + ", " + words.Lower(s.Today, done.PaidOn), undo}
	}
	t := Toast{words.Count(done.Payments, "payment"), " marked paid.", "Nothing is overdue now", undo}
	if n := bills.Sum(s.Bills, s.Cycle).OverduePayments; n > 0 {
		t.Small = words.Count(n, "payment") + " still overdue"
	}
	return t
}

func Unticked(u bills.Undone) Toast {
	t := Toast{Strong: "Undone."}
	switch {
	case u.Payments == 0:
		t.Small = "It was undone already"
	case !u.Waits: // the bill pays by itself now
	case u.Payments == 1:
		t.Small = u.Bill + " is left to pay"
	default:
		t.Small = words.Count(u.Payments, "payment") + " are left to pay"
	}
	return t
}

func Corrected(b models.Bill, _ date.Date) Toast {
	return Toast{Strong: b.Name, Text: " is corrected."}
}

func NotPaid(b models.Bill, due date.Date) Toast {
	return Toast{b.Name, " is not paid.", "It is left to pay now", &Change{Method: "delete", URL: billURL(b.ID) + "/dues/" + due.String() + "/not-paid"}}
}

func AssumedAgain(b models.Bill, _ date.Date) Toast {
	return Toast{Strong: b.Name, Text: " is assumed paid again."}
}

func undoChange(c pools.Change) *Change {
	return &Change{Method: "delete", URL: poolURL(c.Pool.ID) + "/changes/" + strconv.Itoa(c.Version)}
}

func PutIn(c pools.Change, cents int64, rest bool) Toast {
	t := Toast{Strong: words.MYR(cents), Text: " is in " + c.Pool.Name + ".", Undo: undoChange(c)}
	switch {
	case rest:
		t.Small = cmp.Or(nextCycle(c.Pool), "That is all for this cycle")
	case c.Pool.State == pools.Done:
		t.Small = "Done for this cycle"
	case c.Pool.State == pools.Put:
		t.Small = "It still asks for " + words.MYR(c.Pool.Still)
	case c.Pool.State == pools.Reached:
		t.Small = "Goal reached"
	default:
		t.Small = "It has " + words.MYR(c.Pool.Balance) + " now"
	}
	return t
}

func AmountChanged(c pools.Change) Toast {
	return Toast{Strong: c.Pool.Name, Text: " has " + words.MYR(c.Pool.Balance) + " now.", Undo: undoChange(c)}
}

func AmountRemoved(c pools.Change, cents int64) Toast {
	return Toast{Strong: words.MYR(cents), Text: " is out of " + c.Pool.Name + ".", Undo: undoChange(c)}
}

func Skipped(c pools.Change) Toast {
	small := "No money recorded this cycle"
	if c.Pool.In > 0 {
		small = "The rest of this cycle"
	}
	return Toast{c.Pool.Name, " is skipped.", cmp.Or(nextCycle(c.Pool), small), undoChange(c)}
}

func SkipRemoved(c pools.Change) Toast {
	t := Toast{Strong: c.Pool.Name, Text: " is not skipped any more.", Undo: undoChange(c)}
	if c.Pool.State == pools.Put {
		t.Text = " asks for " + words.MYR(c.Pool.Still) + " again."
	}
	return t
}

// BalanceIs is after a corrected balance, and after one that is removed.
func BalanceIs(c pools.Change) Toast {
	return Toast{Strong: c.Pool.Name, Text: " is now " + words.MYR(c.Pool.Balance) + ".", Undo: undoChange(c)}
}

func ChangeUndone(p pools.Pool) Toast {
	return Toast{Strong: "Undone.", Small: p.Name + " has " + words.MYR(p.Balance)}
}

func PoolClosed(p pools.Pool) Toast {
	return Toast{Strong: p.Name, Text: " is closed, with " + words.MYR(p.Balance) + " in it.", Undo: &Change{Method: "delete", URL: poolURL(p.ID) + "/closing"}}
}

func PoolReopened(p pools.Pool) Toast {
	return Toast{Strong: p.Name, Text: " is open again.", Undo: &Change{Method: "post", URL: poolURL(p.ID) + "/closing"}}
}

func CycleStarts(s *book.State) Toast {
	return Toast{Strong: "Your cycle", Text: " starts on day " + strconv.Itoa(s.Day) + ".", Small: words.Span(s.Today, s.Cycle) + " now"}
}
