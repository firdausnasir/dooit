package commands

import (
	"context"
	"flag"
	"os"
	"slices"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/services"
	"app/statement"
	"app/support/money"
)

// Parse prints what the parser sees without saving anything.
type Parse struct {
	text                  bool
	accountType, password string
}

func (*Parse) Name() string { return "parse" }
func (*Parse) Description() string {
	return "Show what the parser reads in a statement, without saving it"
}

func (*Parse) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "The statement PDF", Required: true}}
}

func (p *Parse) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&p.text, "text", false, "Print the extracted text, with long numbers masked")
	flags.StringVar(&p.accountType, "type", "", "`credit` or debit, when it is not detected")
	flags.StringVar(&p.password, "password", "", "The PDF `password`")
}

func (p *Parse) Run(ctx context.Context, c *console.Console) error {
	pdf, err := os.ReadFile(c.Args[0])
	if err != nil {
		return err
	}
	passwords := slices.Clone(services.From(ctx).First.Passwords)
	if p.password != "" {
		passwords = append(passwords, p.password)
	}
	text, _, err := statement.ReadPDF(ctx, pdf, passwords)
	if err != nil {
		return err
	}
	if p.text {
		c.Line(statement.Mask(text))
		return nil
	}
	st, err := statement.Parse(text, p.accountType)
	if err != nil {
		return err
	}
	c.Linef("%s %s %s, %s to %s, verified: %t", st.Bank, st.Type, st.Last4, st.Start.Format(time.DateOnly), st.End.Format(time.DateOnly), st.Verified)
	for _, r := range st.Rows {
		c.Linef("%s %12s  %-6s  %-4s  %s", r.Date.Format(time.DateOnly), money.Decimal(r.Cents), r.Direction, r.Last4, r.Description)
	}
	return nil
}
