package cards

import (
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/ledger"
	"app/services"
)

type change struct {
	Name  *string `json:"name"`
	Bank  *string `json:"bank"` // the owner's name for its bank
	InUse *bool   `json:"inUse"`
	Keep  *bool   `json:"keep"` // still in use, although statements are missing
}

func Update(r *web.Request) *web.Response {
	text, err := update(r)
	return state.After(r, err, text)
}

// update saves the change, and returns the message for it.
func update(r *web.Request) (string, error) {
	id, err := r.PathInt("card")
	if err != nil {
		return "", err
	}
	body, err := input.Read[change](r)
	if err != nil {
		return "", err
	}
	book := services.From(r).Ledger
	l, err := book.Ledger(r)
	if err != nil {
		return "", err
	}
	card, ok := l.Account(id)
	if !ok {
		return "", &db.NotFoundError{Table: "accounts"}
	}
	var c ledger.CardChange
	text := "Saved"
	if c.BankName, err = ownName(body.Bank, card.Bank); err != nil {
		return "", err
	}
	if c.Name, err = ownName(body.Name, card.BankLabel()); err != nil {
		return "", err
	}
	if body.InUse != nil {
		closed := ""
		text = "Expecting its statements again"
		if !*body.InUse {
			text = "No longer expecting its statements"
			closed = l.Covered(id).End.Format(time.DateOnly)
		}
		c.Closed = &closed
	}
	if body.Keep != nil {
		asked := ""
		if due := l.Overdue(card); *body.Keep && len(due) > 0 {
			asked = due[len(due)-1].End.Format(time.DateOnly)
		}
		c.Asked = &asked
	}
	return text, book.ChangeCard(r, id, c)
}

// ownName tidies a name the owner typed. The usual name is saved as empty, so it
// keeps following what it stands for.
func ownName(typed *string, usual string) (*string, error) {
	if typed == nil {
		return nil, nil
	}
	name := strings.Join(strings.Fields(*typed), " ")
	if utf8.RuneCountInString(name) > 40 {
		return nil, input.Problem("A name can have up to 40 letters")
	}
	if name == usual {
		name = ""
	}
	return &name, nil
}
