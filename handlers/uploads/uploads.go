package uploads

import (
	"io"

	"go.laravel.com/web"

	"app/handlers/input"
	"app/imports"
	"app/services"
)

type View struct {
	Status imports.Status `json:"status"`
	Text   string         `json:"text"`
	Cards  []Card         `json:"cards"`
}

type Card struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Line string `json:"line"`
	New  bool   `json:"new"`
}

// Store reads one statement and saves it.
func Store(r *web.Request) *web.Response {
	var form struct {
		File     *web.Upload `json:"file"`
		Password string      `json:"password"`
		Remember string      `json:"remember"`
		Unused   string      `json:"unused"`
	}
	if err := r.BindInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.File == nil {
		return web.Fail(input.Problem("No file was sent"))
	}
	pdf, err := read(form.File)
	if err != nil {
		return web.Fail(err)
	}
	result, err := services.From(r).Imports.Import(r, imports.File{
		Name: form.File.Name, PDF: pdf, Password: form.Password, Remember: form.Remember == "1", Unused: form.Unused == "1"})
	if err != nil {
		return web.Fail(err)
	}
	now, err := services.From(r).Ledger.State(r)
	if err != nil {
		return web.Fail(err)
	}
	v := View{Status: result.Status, Text: result.Text, Cards: []Card{}}
	for _, c := range result.Cards {
		if card, ok := now.Card(c.ID); ok {
			v.Cards = append(v.Cards, Card{c.ID, card.Name, card.Line, c.New})
		}
	}
	return web.JSON(v)
}

func read(upload *web.Upload) ([]byte, error) {
	file, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}
