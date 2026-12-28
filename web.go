package main

import (
	"cmp"
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// The built interface. See ui/ and the Dockerfile.
//
//go:embed all:dist
var dist embed.FS

const (
	maxPDF          = 20 << 20
	settingCycleDay = "cycle_day"
)

type server struct {
	store *Store
	vault vault
	today func() time.Time
	// unmatched holds the masked text of statements that failed their balance
	// check, so the parser can be fixed. Everything else is discarded.
	unmatched string

	mu     sync.Mutex
	latest *snapshot
}

// snapshot is everything worked out from one version of the database. Requests
// share it, so nothing may change it after it is made.
type snapshot struct {
	version int64
	ledger  *ledger
	view    stateView
}

func (s *server) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/state", s.api(func(*http.Request) error { return nil }))
	mux.HandleFunc("GET /api/transactions", s.transactions)
	mux.HandleFunc("POST /api/upload", s.upload)
	mux.HandleFunc("POST /api/cards/{id}", s.api(s.changeCard))
	mux.HandleFunc("DELETE /api/statements/{id}", s.api(s.deleteStatement))
	mux.HandleFunc("POST /api/cycle", s.api(s.setCycleDay))
	mux.HandleFunc("POST /api/answers", s.api(s.answer))
	mux.HandleFunc("POST /api/category", s.api(s.setCategory))
	mux.HandleFunc("POST /api/passwords", s.api(s.savePassword))
	mux.HandleFunc("DELETE /api/passwords", s.api(func(r *http.Request) error { return s.vault.clear(r.Context()) }))
	mux.HandleFunc("DELETE /api/passwords/{id}", s.api(func(r *http.Request) error {
		id, err := pathID(r)
		if err != nil {
			return err
		}
		return s.vault.remove(r.Context(), id)
	}))
	mux.HandleFunc("GET /api/export.csv", s.exportCSV)
	mux.HandleFunc("GET /api/backup", s.backup)
	mux.HandleFunc("GET /api/", http.NotFound)
	mux.HandleFunc("GET /", s.page)
	// The service worker takes shared files (see ui/src/sw.js). They only get here when
	// it is not running yet, and then the app opens without them.
	mux.HandleFunc("POST /share", func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, "/", http.StatusSeeOther) })
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := s.store.db.PingContext(r.Context()); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		io.WriteString(w, "ok")
	})
	// There is no login, so at least refuse writes sent from other websites.
	return secureHeaders(compressed(http.NewCrossOriginProtection().Handler(mux)))
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		// Bar lengths are set from script through the style object, which this allows.
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// page serves the built files, and the app itself for every other address so
// that a month or card can be opened by its link.
func (s *server) page(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if info, err := fs.Stat(dist, "dist/"+name); name == "" || err != nil || info.IsDir() {
		if path.Ext(name) != "" {
			http.NotFound(w, r)
			return
		}
		name = "index.html"
	}
	if strings.HasPrefix(name, "assets/") { // the name changes with the content
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	if path.Ext(name) == ".webmanifest" { // Alpine does not know this type
		w.Header().Set("Content-Type", "application/manifest+json")
	}
	if name == "index.html" {
		// ServeFileFS redirects this name to "./".
		body, err := dist.ReadFile("dist/index.html")
		if err != nil {
			http.Error(w, "The interface is not built. Build the Docker image, or run npm run build in ui.", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(body)
		return
	}
	http.ServeFileFS(w, r, dist, "dist/"+name)
}

// problem is an error whose text is meant for the owner.
type problem string

func (p problem) Error() string { return string(p) }

// snapshot works everything out again only after a write or on a new day.
func (s *server) snapshot(ctx context.Context) (*snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	// Read before the data: a write in between makes this copy old, never wrong.
	version, day := s.store.version.Load(), s.today()
	if c := s.latest; c != nil && c.version == version && c.ledger.today.Equal(day) {
		return c, nil
	}
	l, err := s.readLedger(ctx, day)
	if err != nil {
		return nil, err
	}
	s.latest = &snapshot{version, l, l.view()}
	return s.latest, nil
}

func (s *server) ledger(ctx context.Context) (*ledger, error) {
	c, err := s.snapshot(ctx)
	if err != nil {
		return nil, err
	}
	return c.ledger, nil
}

func (s *server) readLedger(ctx context.Context, day time.Time) (*ledger, error) {
	txns, err1 := s.store.Txns(ctx)
	accounts, err2 := s.store.Accounts(ctx)
	statements, err3 := s.store.Statements(ctx)
	answers, err4 := s.store.Answers(ctx)
	text, err5 := s.store.Setting(ctx, settingCycleDay)
	if err := errors.Join(err1, err2, err3, err4, err5); err != nil {
		return nil, err
	}
	cycleDay, err := parseCycleDay(text)
	if err != nil {
		return nil, err
	}
	return newLedger(day, cycleDay, txns, accounts, statements, answers), nil
}

func parseCycleDay(text string) (int, error) {
	if text == "" {
		return 1, nil
	}
	day, err := strconv.Atoi(text)
	if err != nil || day < 1 || day > 31 {
		return 0, problem("The day must be from 1 to 31")
	}
	return day, nil
}

func (s *server) state(ctx context.Context) (stateView, error) {
	c, err := s.snapshot(ctx)
	if err != nil {
		return stateView{}, err
	}
	v := c.view
	v.Passwords = []passwordView{} // its own list, because the snapshot is shared
	saved, err := s.vault.list(ctx)
	if errors.Is(err, errKeyMissing) {
		v.KeyMissing = true
	} else if err != nil {
		return stateView{}, err
	}
	for _, p := range saved {
		bank := cmp.Or(p.Bank, "Any bank")
		if i := slices.IndexFunc(v.PasswordFor, func(b bankView) bool { return b.ID == p.Bank }); i >= 0 {
			bank = v.PasswordFor[i].Name
		}
		v.Passwords = append(v.Passwords, passwordView{p.ID, bank, "Saved " + longDay(p.Created.In(malaysia))})
	}
	return v, nil
}

// api runs a change and answers with the whole new state, so every screen is
// right after one request.
func (s *server) api(change func(*http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := change(r)
		var v stateView
		if err == nil {
			v, err = s.state(r.Context())
		}
		if err != nil {
			s.fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, v)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (s *server) fail(w http.ResponseWriter, err error) {
	var shown problem
	switch {
	case errors.As(err, &shown):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": shown.Error()})
	case errors.Is(err, sql.ErrNoRows):
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "This is not here any more"})
	case errors.Is(err, errKeyMissing):
		writeJSON(w, http.StatusConflict, map[string]string{"error": "Saved passwords cannot be read. See Settings"})
	default:
		log.Printf("request failed: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Something went wrong. See the server log"})
	}
}

func readJSON(r *http.Request, v any) error {
	d := json.NewDecoder(io.LimitReader(r.Body, 16<<10))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return problem("The request could not be read")
	}
	return nil
}

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0, sql.ErrNoRows
	}
	return id, nil
}

// ownName tidies a name the owner typed. The usual name is saved as empty, so it
// keeps following what it stands for.
func ownName(typed *string, usual string) (*string, error) {
	if typed == nil {
		return nil, nil
	}
	name := strings.Join(strings.Fields(*typed), " ")
	if utf8.RuneCountInString(name) > 40 {
		return nil, problem("A name can have up to 40 letters")
	}
	if name == usual {
		name = ""
	}
	return &name, nil
}

func (s *server) changeCard(r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	var body struct {
		Name  *string `json:"name"`
		Bank  *string `json:"bank"` // the owner's name for its bank
		InUse *bool   `json:"inUse"`
		Keep  *bool   `json:"keep"` // still in use, although statements are missing
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	l, err := s.ledger(r.Context())
	if err != nil {
		return err
	}
	card, ok := l.account(id)
	if !ok {
		return sql.ErrNoRows
	}
	var change CardChange
	if change.BankName, err = ownName(body.Bank, card.Bank); err != nil {
		return err
	}
	if change.Name, err = ownName(body.Name, card.BankLabel()); err != nil {
		return err
	}
	if body.InUse != nil {
		closed := ""
		if !*body.InUse {
			closed = l.cover[id].End.Format(dateFormat)
		}
		change.Closed = &closed
	}
	if body.Keep != nil {
		asked := ""
		if due := l.overdue(card); *body.Keep && len(due) > 0 {
			asked = due[len(due)-1].End.Format(dateFormat)
		}
		change.Asked = &asked
	}
	return s.store.SetCard(r.Context(), id, change)
}

func (s *server) deleteStatement(r *http.Request) error {
	id, err := pathID(r)
	if err != nil {
		return err
	}
	hash, err := s.store.DeleteStatement(r.Context(), id)
	if err == nil {
		s.keepUnmatched(hash, "", false)
	}
	return err
}

func (s *server) setCycleDay(r *http.Request) error {
	var body struct {
		Day int `json:"day"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	if body.Day < 1 {
		return problem("The day must be from 1 to 31")
	}
	if _, err := parseCycleDay(strconv.Itoa(body.Day)); err != nil {
		return err
	}
	return s.store.SetSetting(r.Context(), settingCycleDay, strconv.Itoa(body.Day))
}

func (s *server) answer(r *http.Request) error {
	var body struct {
		Key    string `json:"id"`
		Answer string `json:"answer"` // empty takes the answer back
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	allowed := map[string]bool{"": true, answerOwn: true, answerCard: true, answerLoan: true, answerOther: true}
	if strings.HasPrefix(body.Key, unknownCards) {
		allowed = map[string]bool{"": true, answerCount: true}
	}
	if body.Key == "" || !allowed[body.Answer] {
		return problem("That is not one of the answers")
	}
	return s.store.SetAnswer(r.Context(), body.Key, body.Answer)
}

// setCategory moves a shop to another group, in every month. An empty category goes
// back to the automatic one.
func (s *server) setCategory(r *http.Request) error {
	var body struct {
		ID       int64  `json:"id"` // any transaction of that shop
		Category string `json:"category"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	if body.Category != "" && !slices.Contains(categoryNames, body.Category) {
		return problem("That category does not exist")
	}
	l, err := s.ledger(r.Context())
	if err != nil {
		return err
	}
	i := slices.IndexFunc(l.txns, func(t Txn) bool { return t.ID == body.ID })
	if i < 0 {
		return sql.ErrNoRows
	}
	shop := l.txns[i].Description
	if body.Category == categorise(shop) {
		body.Category = ""
	}
	return s.store.SetAnswer(r.Context(), shopKey(shop), body.Category)
}

func (s *server) savePassword(r *http.Request) error {
	var body struct {
		Bank     string `json:"bank"`
		Password string `json:"password"`
	}
	if err := readJSON(r, &body); err != nil {
		return err
	}
	if body.Password == "" {
		return problem("Type the password")
	}
	return s.vault.save(r.Context(), body.Bank, body.Password)
}

func (s *server) transactions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	l, err := s.ledger(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	at, err := time.Parse("2006-01", q.Get("month"))
	if err != nil {
		s.fail(w, problem("That month could not be read"))
		return
	}
	var card int64
	if text := q.Get("card"); text != "" {
		if card, err = strconv.ParseInt(text, 10, 64); err != nil {
			s.fail(w, sql.ErrNoRows)
			return
		}
	}
	after, err := parseCursor(q.Get("after"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, l.transactions(transactionsQuery{
		Month: monthEndingIn(at.Year(), at.Month(), l.cycleDay), Card: card, Category: q.Get("category"), Out: q.Get("out") == "1", After: after}))
}

// Upload results. The browser sends one file at a time, and sends a locked file
// again with its password, so the server never holds on to a statement.
const (
	uploadSaved    = "saved"
	uploadReplaced = "replaced" // the same file as before
	uploadSame     = "same"     // another file, but nothing new in it
	uploadLocked   = "locked"
	uploadUnused   = "unused" // no transactions: is that right?
	uploadFailed   = "failed"
)

type uploadView struct {
	Status string       `json:"status"`
	Text   string       `json:"text"`
	Cards  []uploadCard `json:"cards"`
	State  *stateView   `json:"state"`
}

type uploadCard struct {
	ID  int64 `json:"id"`
	New bool  `json:"new"`
}

func (s *server) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxPDF+1<<20)
	if err := r.ParseMultipartForm(maxPDF + 1<<20); err != nil {
		s.fail(w, problem("This file is larger than 20 MB"))
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("file")
	if err != nil {
		s.fail(w, problem("No file was sent"))
		return
	}
	defer file.Close()
	pdf, err := io.ReadAll(file)
	if err != nil {
		s.fail(w, err)
		return
	}
	v, err := s.importPDF(r.Context(), header.Filename, pdf, r.FormValue("password"), r.FormValue("remember") == "1", r.FormValue("unused") == "1")
	if err != nil {
		s.fail(w, err)
		return
	}
	state, err := s.state(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	v.State = &state
	writeJSON(w, http.StatusOK, v)
}

func (s *server) importPDF(ctx context.Context, filename string, pdf []byte, password string, remember, unused bool) (uploadView, error) {
	v := uploadView{Status: uploadFailed, Cards: []uploadCard{}}
	saved, err := s.vault.list(ctx)
	if err != nil && !errors.Is(err, errKeyMissing) {
		return v, err
	}
	var passwords []string
	if password != "" {
		passwords = append(passwords, password)
	}
	for _, p := range saved {
		if p.Text != "" {
			passwords = append(passwords, p.Text)
		}
	}
	text, opened, err := extractText(ctx, pdf, passwords)
	switch {
	case errors.Is(err, errLocked):
		v.Status, v.Text = uploadLocked, "It needs a password"
		if password != "" {
			v.Text = "That password did not open it"
		}
		return v, nil
	case errors.Is(err, errScanned):
		v.Text = "This is a scan. Use the PDF from your bank"
		return v, nil
	case errors.Is(err, errNotPDF):
		v.Text = "This is not a PDF that can be read"
		return v, nil
	case err != nil:
		return v, err
	}
	st, err := parseStatement(text, "")
	s.keepUnmatched(fileHash(pdf), text, err != nil && !(unused && errors.Is(err, errNoRows)) || err == nil && !st.Verified)
	switch {
	case errors.Is(err, errNoRows) && !unused:
		v.Status, v.Text = uploadUnused, fmt.Sprintf("%s %s, %s. No transactions found", st.Bank, st.Last4, span(Period{st.Start, st.End}))
		return v, nil
	case errors.Is(err, errNoRows):
		st.Verified = true // the owner says the card was not used
	case err != nil:
		v.Text = "This layout is not supported yet"
		return v, nil
	}
	result, err := s.store.Import(ctx, filename, pdf, st)
	switch {
	case errors.Is(err, errAlreadyImported):
		v.Status, v.Text = uploadSame, "Already added"
		return v, nil
	case err != nil:
		return v, err
	}
	for _, c := range result.Cards {
		v.Cards = append(v.Cards, uploadCard{c.ID, c.New})
	}
	v.Status, v.Text = uploadSaved, span(Period{result.Start, result.End})
	if result.Replaced {
		v.Status = uploadReplaced
	}
	return v, s.passwordWorked(ctx, saved, opened, st.Bank, remember && opened == password)
}

// passwordWorked files the password that opened a statement under its bank.
func (s *server) passwordWorked(ctx context.Context, saved []savedPassword, opened, bank string, remember bool) error {
	if opened == "" {
		return nil
	}
	if remember {
		return s.vault.save(ctx, bank, opened)
	}
	for _, p := range saved {
		if p.Text == opened && p.Bank == "" {
			return s.vault.setBank(ctx, p.ID, bank)
		}
	}
	return nil
}

// keepUnmatched saves the masked text of a statement that failed its check, and
// removes it once the statement passes or is deleted.
func (s *server) keepUnmatched(hash, text string, keep bool) {
	path := filepath.Join(s.unmatched, hash+".txt")
	var err error
	if keep {
		if err = os.MkdirAll(s.unmatched, 0o700); err == nil {
			err = os.WriteFile(path, []byte(maskText(text)), 0o600)
		}
	} else if err = os.Remove(path); errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if err != nil {
		log.Printf("unmatched statement text: %v", err)
	}
}
