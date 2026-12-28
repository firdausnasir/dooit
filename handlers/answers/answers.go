package answers

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/web"

	"app/handlers/input"
	"app/handlers/state"
	"app/ledger"
	"app/services"
	"app/settings"
)

// Store saves what the owner says a payment is.
func Store(r *web.Request) *web.Response {
	body, err := input.Read[struct {
		Key    string `json:"id"`
		Answer string `json:"answer"` // empty takes the answer back
	}](r)
	if err != nil {
		return state.After(r, err, "")
	}
	allowed := []string{"", ledger.AnswerOwn, ledger.AnswerCard, ledger.AnswerLoan, ledger.AnswerOther}
	if strings.HasPrefix(body.Key, ledger.UnknownCards) {
		allowed = []string{"", ledger.AnswerCount}
	}
	if body.Key == "" || !slices.Contains(allowed, body.Answer) {
		return state.After(r, input.Problem("That is not one of the answers"), "")
	}
	return state.After(r, services.From(r).Ledger.Write(r, func(ctx context.Context) error {
		return settings.SetAnswer(ctx, body.Key, body.Answer)
	}), "")
}
