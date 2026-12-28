package main

import (
	"cmp"
	"regexp"
	"strings"
	"time"
)

// Kinds decide what a transaction does to the cycle total.
const (
	kindSpend       = "spend"        // adds to spending
	kindRefund      = "refund"       // reduces spending
	kindIncome      = "income"       // ignored
	kindCardPayment = "card_payment" // ignored: the purchases are already counted on the card
	kindOwnTransfer = "own_transfer" // ignored: money moved between your own accounts
)

var (
	refundRe      = regexp.MustCompile(`(?i)refund|revers|rebate|cash ?back|chargeback`)
	paymentInRe   = regexp.MustCompile(`(?i)payment|pymt|bayaran|thank you|terima kasih|auto ?(pay|debit)|jompay|\bibg\b|duitnow|\bfpx\b|transfer|giro`)
	cardPaymentRe = regexp.MustCompile(`(?i)credit ?card|kad kredit|\bcc (payment|pymt)|(payment|pymt) to cc\b`)
	transferRe    = regexp.MustCompile(`(?i)transfer|trsf|\btrf\b|\bibg\b|duitnow|instant|fund|\bfpx\b|pindahan`)
)

type Txn struct {
	ID          int64
	StatementID int64
	AccountID   int64
	AccountType string
	Date        time.Time
	Description string
	Cents       int64
	Direction   string

	// Worked out by classify, never stored.
	Kind     string
	Category string
	Chosen   bool   // the owner chose the category
	Key      string // what the owner's answer about this transfer is saved under
	Payee    string // who a transfer went to, when the statement says
	Unpaired bool   // a card payment that reached no card here
	CardKey  string // the same as Key, for such a payment
}

func baseKind(t Txn) string {
	refund := refundRe.MatchString(t.Description)
	switch {
	case t.Direction == moneyOut && t.AccountType == accountDebit && cardPaymentRe.MatchString(t.Description):
		return kindCardPayment
	case t.Direction == moneyOut:
		return kindSpend
	case refund:
		return kindRefund
	case t.AccountType == accountDebit:
		return kindIncome
	case paymentInRe.MatchString(t.Description):
		return kindCardPayment
	default:
		return kindRefund // any other credit on a card is money back
	}
}

// What the owner says a payment is.
const (
	answerOwn    = "own"    // to their own account
	answerCard   = "card"   // paying a card
	answerLoan   = "loan"   // a loan
	answerOther  = "other"  // someone else
	answerCount  = "count"  // a payment to a card that is not here, counted as spent
	unknownCards = "card: " // starts the key of an answer about such a payment
)

var (
	qrRe      = regexp.MustCompile(`(?i)\bqr\b|debit card|\bpos\b`)
	genericRe = regexp.MustCompile(`(?i)^(instant|transfers?|trsf|trf|ibg|giro|duitnow|funds?|fpx|pindahan|online|payment|pymt|to|from|fr|a/?c|acc|account|akaun|ref|cr|dr|ibk|via|other|third|party|interbank|intrabank)$`)
)

// payee returns the name in a transfer's description, without the bank's own
// words in front and without references. It is empty when the statement names nobody.
func payee(description string) string {
	var words []string
	for _, w := range strings.Fields(description) {
		w = strings.Trim(w, ".,:;*-/()")
		if w == "" || strings.ContainsAny(w, "0123456789") || len(words) == 0 && genericRe.MatchString(w) {
			continue
		}
		words = append(words, w)
	}
	return strings.Join(words, " ")
}

// answerKey is the same for every transfer to one name. A transfer that names
// nobody gets a key of its own.
func answerKey(t Txn, name string) string {
	if name != "" {
		return strings.ToUpper(name)
	}
	return strings.Join([]string{t.Date.Format(dateFormat), decimal(t.Cents), t.Description}, " ")
}

// classify works out what every transaction does to the total. It always starts
// from scratch, so the result does not depend on the order of uploads or answers.
func classify(txns []Txn, answers map[string]string) {
	categories, chosen := map[string]string{}, map[string]string{} // the same shops come back every month
	for i := range txns {
		t := &txns[i]
		if _, ok := categories[t.Description]; !ok {
			categories[t.Description] = categorise(t.Description)
			own := answers[shopKey(t.Description)]
			chosen[t.Description] = cmp.Or(mergedCategories[own], own)
		}
		t.Kind, t.Category = baseKind(*t), categories[t.Description]
		t.Chosen, t.Key, t.Payee, t.Unpaired, t.CardKey = false, "", "", false, ""
	}
	// A card payment shows up twice: leaving the bank account and reaching the card.
	paid := pair(txns, 5,
		func(in Txn) bool { return in.AccountType == accountCredit && in.Kind == kindCardPayment },
		func(out Txn) bool {
			return out.AccountType == accountDebit && out.Direction == moneyOut && !strings.Contains(strings.ToUpper(out.Description), "DEBIT CARD")
		},
		kindCardPayment)
	pair(txns, 2,
		func(in Txn) bool { return in.AccountType == accountDebit && in.Kind == kindIncome },
		func(out Txn) bool {
			return out.AccountType == accountDebit && out.Kind == kindSpend && transferRe.MatchString(out.Description)
		},
		kindOwnTransfer)

	for i := range txns {
		t := &txns[i]
		if t.AccountType != accountDebit || t.Direction != moneyOut {
			continue
		}
		// Only a transfer that names no known shop is worth asking about.
		if t.Kind == kindSpend && t.Category == categoryTransfers && transferRe.MatchString(t.Description) && !qrRe.MatchString(t.Description) {
			t.Payee = payee(t.Description)
			t.Key = answerKey(*t, t.Payee)
			switch answers[t.Key] {
			case answerOwn:
				t.Kind = kindOwnTransfer
			case answerCard:
				t.Kind = kindCardPayment
			case answerLoan:
				t.Category = categoryLoans
			}
		}
		if t.Kind == kindCardPayment && !paid[i] {
			t.CardKey = unknownCards + answerKey(*t, payee(t.Description))
			if answers[t.CardKey] == answerCount {
				t.Kind, t.Category = kindSpend, categoryTransfers
			} else {
				t.Unpaired = true
			}
		}
	}
	// Last, so that it changes only the group and never whether something counts.
	for i := range txns {
		if own := chosen[txns[i].Description]; own != "" {
			txns[i].Category, txns[i].Chosen = own, true
		}
	}
}

// pair links each incoming transaction to at most one outgoing transaction of the
// same amount in another account, within maxDays, and marks the outgoing side.
// It returns the outgoing transactions it linked.
func pair(txns []Txn, maxDays int, isIn, isOut func(Txn) bool, kind string) map[int]bool {
	byAmount := map[int64][]int{}
	for i, t := range txns {
		if isOut(t) {
			byAmount[t.Cents] = append(byAmount[t.Cents], i)
		}
	}
	used := map[int]bool{}
	for _, in := range txns {
		if !isIn(in) {
			continue
		}
		best, bestScore := -1, 0
		for _, i := range byAmount[in.Cents] {
			out := txns[i]
			days := int(abs(int64(in.Date.Sub(out.Date).Hours() / 24)))
			if used[i] || out.AccountID == in.AccountID || days > maxDays {
				continue
			}
			// Prefer a row whose text already says so, then the closest date.
			score := days * 2
			if out.Kind != kind {
				score += 100
			}
			if best < 0 || score < bestScore {
				best, bestScore = i, score
			}
		}
		if best >= 0 {
			used[best] = true
			txns[best].Kind = kind
		}
	}
	return used
}
