package feature_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/bootstrap"
	"app/owner"
	"app/services"
	"app/tests"
	"app/tests/samples"
)

const (
	secret   = "correct horse battery"
	mistaken = "These credentials do not match our records."
)

// withOwner starts the app with its owner made, and nobody logged in.
func withOwner(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	client := tests.Guest(t, with...)
	if _, err := owner.Create(client.Context(), "Aina Tester", secret); err != nil {
		t.Fatal(err)
	}
	return client
}

// send posts a form the way the interface does, from the page it is on.
func send(client *laraveltest.Client, from, method, path string, body fields) *webtest.Response {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	if client = client.From(from); method == http.MethodPut {
		return client.PutBody(path, "application/json", data)
	}
	return client.PostBody(path, "application/json", data)
}

// expectError returns what the page says about a field. It fails when it says nothing.
func expectError(t testing.TB, res *webtest.Response, field string) string {
	t.Helper()
	text := res.Prop[string]("errors." + field)
	if text == "" {
		t.Errorf("nothing is said about %s", field)
	}
	return text
}

func logIn(client *laraveltest.Client, password string, remember bool) *webtest.Response {
	return send(client, "/login", http.MethodPost, "/login", fields{"password": password, "remember": remember})
}

var (
	pages = []string{"/", "/cards", "/settings", "/settings/passwords", "/months/2026-12", "/nothing"}
	files = []string{"/api/export.csv", "/api/backup", "/api/offline", "/api/nothing"}
)

func TestGuests(t *testing.T) {
	client := tests.Guest(t).WithoutRedirects()
	open := func() {
		t.Helper()
		for _, path := range files[:3] {
			client.Get(path).AssertUnauthorized().AssertJSONPath("error", "Unauthenticated.")
		}
		pdf := webtest.File{Field: "file", Name: "a.pdf", Content: samples.PDF(samples.Text("account"))}
		client.Upload("/api/upload", nil, pdf).AssertUnauthorized()
		client.AssertDatabaseCount("statements", 0)
		client.Get("/healthz").AssertOK()
		client.Get("/sw.js").AssertOK()
		client.PostBody("/share", "text/plain", []byte("x")).AssertStatus(http.StatusSeeOther).AssertHeader("Location", "/")
	}

	// A new app has no owner, and every screen leads to the one that makes them.
	for _, path := range append(pages, "/login") {
		client.Get(path).AssertRedirect("/setup")
	}
	send(client, "/login", http.MethodPost, "/login", fields{"password": secret}).AssertRedirect("/setup")
	open()

	if _, err := owner.Create(client.Context(), "Aina Tester", secret); err != nil {
		t.Fatal(err)
	}
	for _, path := range pages {
		client.Get(path).AssertRedirect("/login").AssertGuest()
	}
	send(client, "/settings", http.MethodPut, "/settings/cycle", fields{"day": 9}).AssertRedirect("/login")
	send(client, "/", http.MethodPost, "/logout", nil).AssertRedirect("/login")
	send(client, "/settings", http.MethodPut, "/settings/password", fields{"current_password": secret, "password": "another one", "password_confirmation": "another one"}).AssertRedirect("/login")
	client.AssertDatabaseMissing("settings", db.Values{"key": "cycle_day", "value": "9"})
	open()

	// What a guest is shown says nothing about the owner, and nothing about the money.
	page := client.Get("/login").AssertOK().AssertInertia("Auth/Login").AssertPropMissing("name").
		AssertProp("auth.user", nil).AssertPropCount("questions", 0).AssertProp("newTotal", "")
	if strings.Contains(page.Body, "Aina") {
		t.Error("the login page names the owner to a guest")
	}
}

func TestSetup(t *testing.T) {
	client := tests.Guest(t)
	client.Get("/setup").AssertOK().AssertInertia("Auth/Setup").AssertProp("auth.user", nil)

	good := fields{"name": "  Aina   Tester ", "password": secret, "password_confirmation": secret}
	for field, wrong := range map[string]fields{
		"name":     {"name": " ", "password": secret, "password_confirmation": secret},
		"password": {"name": "Aina", "password": "seven77", "password_confirmation": "seven77"},
	} {
		expectError(t, send(client, "/setup", http.MethodPost, "/setup", wrong).AssertOK().AssertInertia("Auth/Setup").AssertPropCount("errors", 1), field)
	}
	expectError(t, send(client, "/setup", http.MethodPost, "/setup", fields{"name": "Aina", "password": secret, "password_confirmation": secret + "x"}).AssertInertia("Auth/Setup"), "password")
	client.AssertDatabaseEmpty("users")

	// It logs the new owner in, on a device that is remembered.
	send(client.WithoutRedirects(), "/setup", http.MethodPost, "/setup", good).AssertRedirect("/").AssertAuthenticated().AssertCookiePresent("remember_web")
	client.AssertDatabaseCount("users", 1).AssertDatabaseHas("users", db.Values{"id": 1, "name": "Aina Tester"}).AssertDatabaseMissing("users", db.Values{"password": secret})
	client.Get("/").AssertOK().AssertInertia("Months/Index").AssertProp("auth.user.name", "Aina Tester").AssertPropMissing("auth.user.password")

	// Once is all. The owner and a stranger are both sent on, and nothing changes.
	other := client.NewBrowser().WithoutRedirects()
	for _, who := range []*laraveltest.Client{client.WithoutRedirects(), other} {
		who.Get("/setup").AssertRedirect("/login")
		send(who, "/setup", http.MethodPost, "/setup", fields{"name": "Someone Else", "password": "another password", "password_confirmation": "another password"}).AssertRedirect("/login")
	}
	client.AssertDatabaseCount("users", 1).AssertDatabaseHas("users", db.Values{"name": "Aina Tester"})
	other.Get("/").AssertRedirect("/login")
	logIn(other, "another password", true).AssertGuest()

	// Two people who finish the first screen in the same moment: one of them is the owner.
	if _, err := owner.Create(client.Context(), "Someone Else", "another password"); !errors.Is(err, owner.ErrExists) {
		t.Errorf("a second owner: %v", err)
	}
}

func TestLogin(t *testing.T) {
	client := withOwner(t)
	logIn(client, "not the password", true).AssertOK().AssertInertia("Auth/Login").AssertProp("errors.password", mistaken).AssertGuest()
	expectError(t, logIn(client, "", true).AssertInertia("Auth/Login").AssertGuest(), "password")

	// A refusal is worded the same way whatever was wrong, and names nobody. A guess
	// that is almost right reads no differently from one that is far off.
	for _, guess := range []string{secret + "x", secret[:len(secret)-1], strings.ToUpper(secret)} {
		refused := logIn(client.NewBrowser(), guess, false).AssertInertia("Auth/Login").AssertProp("errors.password", mistaken).AssertPropCount("errors", 1).AssertGuest()
		if strings.Contains(refused.Body, "Aina") {
			t.Errorf("the answer to %q names the owner", guess)
		}
	}

	// The owner lands on the page that sent them to the login.
	bare := client.WithoutRedirects()
	bare.WithHeader("Sec-Fetch-Mode", "navigate").Get("/cards").AssertRedirect("/login")
	logIn(bare, secret, false).AssertRedirect("/cards").AssertAuthenticated().AssertCookieMissing("remember_web")
	client.Get("/settings").AssertOK().AssertInertia("Settings/Index").AssertProp("auth.user.name", "Aina Tester")
	client.Get("/api/offline").AssertOK()
	bare.Get("/login").AssertRedirect("/")
	// What public/sw.js sends to keep a page. A guest gets a 401 for it, not the login
	// page under the address of another page.
	version := client.Get("/api/offline").AssertOK().JSON[map[string]any]()["version"].(string)
	worker := bare.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).WithHeader("X-Requested-With", "XMLHttpRequest")
	worker.Get("/cards").AssertOK().AssertHeader("X-Inertia", "true").AssertInertia("Cards/Index")

	// Logging out ends it, and tells the browser to forget the pages it kept.
	out := send(client, "/", http.MethodPost, "/logout", nil).AssertOK().AssertInertia("Auth/Login").AssertGuest()
	if !strings.Contains(out.Body, `"clearHistory":true`) {
		t.Error("the back button still has the pages")
	}
	bare.Get("/").AssertRedirect("/login")
	client.Get("/api/offline").AssertUnauthorized()
	worker.Get("/cards").AssertUnauthorized()

	// A remembered device comes back without the password, until any device logs out.
	logIn(bare, secret, true).AssertRedirect("/").AssertCookiePresent("remember_web")
	session := config.From(client.Context()).Session.Cookie
	kept, _ := client.Cookie("remember_web")
	phone := client.NewBrowser()
	phone.SetCookie("remember_web", kept)
	phone.Get("/").AssertOK().AssertInertia("Months/Index")
	phone.Get("/api/offline").AssertOK()
	send(client, "/", http.MethodPost, "/logout", nil).AssertGuest()
	again := client.NewBrowser()
	again.SetCookie("remember_web", kept)
	again.WithoutRedirects().Get("/").AssertRedirect("/login")
	if session == "" {
		t.Error("the session cookie has no name")
	}
}

// A browser asks for more than the pages a person opens: an icon that is not there, a
// font, a page ahead of a click. None of them is where the owner goes after the password.
func TestLoginOpensOnlyWhatAPersonAskedFor(t *testing.T) {
	client := withOwner(t).WithoutRedirects()
	logIn(client.NewBrowser().WithoutRedirects(), secret, false).AssertRedirect("/")

	icon := client.NewBrowser().WithoutRedirects()
	icon.WithHeader("Sec-Fetch-Mode", "no-cors").WithHeader("Accept", "image/avif,image/webp,*/*").Get("/favicon.ico").AssertRedirect("/login")
	logIn(icon, secret, false).AssertRedirect("/")

	// The page stays the one that was opened, whatever the browser asks for after it.
	both := client.NewBrowser().WithoutRedirects()
	both.WithHeader("Sec-Fetch-Mode", "navigate").Get("/cards").AssertRedirect("/login")
	both.WithHeader("Sec-Fetch-Mode", "no-cors").WithHeader("Accept", "image/avif,image/webp,*/*").Get("/favicon.ico").AssertRedirect("/login")
	both.WithHeader("Sec-Fetch-Mode", "navigate").WithHeader("Purpose", "prefetch").Get("/settings").AssertRedirect("/login")
	logIn(both, secret, false).AssertRedirect("/cards")

	// A link in the app after the login ended somewhere else.
	owner := client.NewBrowser()
	logIn(owner, secret, false).AssertAuthenticated()
	version := owner.Get("/api/offline").AssertOK().JSON[map[string]any]()["version"].(string)
	link := client.NewBrowser().WithoutRedirects()
	link.WithHeader("X-Inertia", "true").WithHeader("X-Inertia-Version", version).WithHeader("X-Requested-With", "XMLHttpRequest").
		WithHeader("Accept", "text/html, application/xhtml+xml").WithHeader("Sec-Fetch-Mode", "cors").Get("/settings").AssertRedirect("/login")
	logIn(link, secret, false).AssertRedirect("/settings")

	// Plain http from another machine: the browser does not say what it is doing.
	plain := client.NewBrowser().WithoutRedirects()
	plain.WithHeader("Sec-Fetch-Mode", "").WithHeader("Accept", "text/html,application/xhtml+xml").Get("/settings").AssertRedirect("/login")
	plain.WithHeader("Sec-Fetch-Mode", "").WithHeader("Accept", "*/*").Get("/apple-touch-icon.png").AssertRedirect("/login")
	logIn(plain, secret, false).AssertRedirect("/settings")
}

// Behind a proxy that ends https the app sees plain http. A browser on https does not
// follow an address that starts with http, so the login and the logout would seem to do
// nothing until the page is loaded again.
func TestAddressesBehindAnHTTPSProxy(t *testing.T) {
	client := withOwner(t).WithoutRedirects().WithHeader("X-Forwarded-Proto", "https")
	for name, res := range map[string]*webtest.Response{
		"a guest":    client.Get("/cards"),
		"the login":  logIn(client, secret, false),
		"the logout": send(client, "/", http.MethodPost, "/logout", nil),
	} {
		if to := res.Header.Get("Location"); !strings.HasPrefix(to, "https://") {
			t.Errorf("%s is sent to %q, which a browser on https refuses", name, to)
		}
	}
	// The proxy does not get to say who is asking: that would undo the slowing down.
	guesser := withOwner(t)
	for i := range 5 {
		logIn(guesser.WithHeader("X-Forwarded-For", "203.0.113."+string(rune('1'+i))), "wrong", false).AssertGuest()
	}
	if text := expectError(t, logIn(guesser.WithHeader("X-Forwarded-For", "203.0.113.99"), "wrong", false), "password"); !strings.HasPrefix(text, "Too many login attempts.") {
		t.Errorf("a new address with every guess gets around the slowing down: %q", text)
	}
}

func TestSealedHistory(t *testing.T) {
	client := tests.New(t)
	if page := client.Get("/"); !strings.Contains(page.Body, `"encryptHistory":true`) {
		t.Error("the pages are not sealed on https")
	}
	// Plain http on a home network. The browser cannot seal there, and says so by
	// leaving this header out.
	if page := client.WithHeader("Sec-Fetch-Site", "").Get("/"); strings.Contains(page.Body, "encryptHistory") {
		t.Error("the pages are sealed where the browser cannot open them")
	}
}

func TestLoginCookiesAreForHTTPSOnly(t *testing.T) {
	client := withOwner(t)
	sent := logIn(client.WithoutRedirects(), secret, true).AssertRedirect("/").Header.Values("Set-Cookie")
	if len(sent) < 3 {
		t.Fatalf("the login sets %d cookies, and it should set the session, the token and the remembered device", len(sent))
	}
	for _, cookie := range sent {
		name, _, _ := strings.Cut(cookie, "=") // the value is a login, and stays out of the output
		if !strings.Contains(cookie, "; Secure") {
			t.Errorf("the cookie %s may travel over plain http", name)
		}
		// The page reads the token to send it back. Nothing else is for a script.
		if name != "XSRF-TOKEN" && !strings.Contains(cookie, "; HttpOnly") {
			t.Errorf("a script can read the cookie %s", name)
		}
	}
}

func TestLoginIsSlowedDown(t *testing.T) {
	client := withOwner(t)
	for range 5 {
		logIn(client, "a guess", true).AssertProp("errors.password", mistaken)
	}
	slow := func(password string) {
		t.Helper()
		if text := expectError(t, logIn(client, password, true).AssertInertia("Auth/Login").AssertGuest(), "password"); !strings.HasPrefix(text, "Too many login attempts.") {
			t.Errorf("the sixth try says %q", text)
		}
	}
	slow("a guess")
	slow(secret)
	client.Travel(61 * time.Second)
	logIn(client.WithoutRedirects(), secret, true).AssertRedirect("/").AssertAuthenticated()
}

func TestPasswordChange(t *testing.T) {
	client := withOwner(t)
	logIn(client, secret, true).AssertAuthenticated()
	phone := client.NewBrowser()
	logIn(phone, secret, true).AssertAuthenticated()

	const next = "a new and longer one"
	put := func(body fields) *webtest.Response {
		return send(client, "/settings", http.MethodPut, "/settings/password", body).AssertOK().AssertInertia("Settings/Index")
	}
	expectError(t, put(fields{"current_password": "not it", "password": next, "password_confirmation": next}).AssertFlashMissing("toast"), "current_password")
	expectError(t, put(fields{"current_password": secret, "password": "seven77", "password_confirmation": "seven77"}), "password")
	expectError(t, put(fields{"current_password": secret, "password": next, "password_confirmation": next + "x"}), "password")
	expectError(t, put(fields{"current_password": secret, "password": strings.Repeat("x", 73), "password_confirmation": strings.Repeat("x", 73)}), "password")
	phone.Get("/").AssertOK().AssertInertia("Months/Index")

	put(fields{"current_password": secret, "password": next, "password_confirmation": next}).AssertPropCount("errors", 0).AssertFlash("toast", "Password changed")
	client.AssertDatabaseMissing("users", db.Values{"password": next})

	// This device stays in. Every other one is out, remembered or not.
	client.Get("/").AssertOK().AssertInertia("Months/Index")
	phone.WithoutRedirects().Get("/").AssertRedirect("/login")
	phone.Get("/api/offline").AssertUnauthorized()
	logIn(phone, secret, true).AssertProp("errors.password", mistaken).AssertGuest()
	logIn(phone, next, true).AssertAuthenticated()
}

func TestPasswordChangeIsSlowedDown(t *testing.T) {
	client := withOwner(t)
	logIn(client, secret, true).AssertAuthenticated()

	const next = "a new and longer one"
	put := func(now string) *webtest.Response {
		body := fields{"current_password": now, "password": next, "password_confirmation": next}
		return send(client, "/settings", http.MethodPut, "/settings/password", body).AssertOK().AssertInertia("Settings/Index")
	}
	for range 5 {
		expectError(t, put("a guess"), "current_password")
	}
	// The sixth try is refused before the password is looked at, right or wrong.
	if text := expectError(t, put(secret).AssertFlashMissing("toast"), "current_password"); !strings.HasPrefix(text, "Too many tries.") {
		t.Errorf("the sixth try says %q", text)
	}
	client.Travel(61 * time.Second)
	put(secret).AssertPropCount("errors", 0).AssertFlash("toast", "Password changed")
}

func TestResetCommand(t *testing.T) {
	const next = "typed in a terminal"
	ask := func(first, second string) []laraveltest.CommandOption {
		return []laraveltest.CommandOption{laraveltest.Answer("New password", first), laraveltest.Answer("The same password again", second)}
	}
	tests.Guest(t).Command("password:reset").AssertFailed().AssertErrorOutputContains("There is no owner yet")

	client := withOwner(t)
	logIn(client, secret, true).AssertAuthenticated()
	phone := client.NewBrowser()
	logIn(phone, secret, true).AssertAuthenticated()

	client.Command("password:reset", ask(next, next+"x")...).AssertFailed().AssertErrorOutputContains("Nothing was changed").AssertOutputMissing(next).AssertErrorOutputMissing(next)
	client.Command("password:reset", laraveltest.Answer("New password", "seven77")).AssertFailed().AssertErrorOutputContains("Use at least 8 characters").AssertOutputMissing("seven77").AssertErrorOutputMissing("seven77")
	client.Get("/").AssertOK().AssertInertia("Months/Index")
	phone.Get("/").AssertOK().AssertInertia("Months/Index")

	client.Command("password:reset", ask(next, next)...).AssertSuccessful().AssertErrorOutputContains("Every device is logged out").AssertOutputMissing(next).AssertErrorOutputMissing(next)
	client.AssertDatabaseMissing("users", db.Values{"password": next}).AssertDatabaseHas("users", db.Values{"remember_token": nil})
	for _, device := range []*laraveltest.Client{client, phone} {
		device.WithoutRedirects().Get("/").AssertRedirect("/login")
		device.Get("/api/offline").AssertUnauthorized()
	}
	logIn(client, secret, true).AssertProp("errors.password", mistaken).AssertGuest()
	logIn(client, next, true).AssertAuthenticated()
}

// A request that says nothing about where it comes from needs the token of its session.
// Browsers on plain http send such requests, and so do programs.
func TestToken(t *testing.T) {
	client := withOwner(t)
	logIn(client, secret, true).AssertAuthenticated()
	token, _ := client.Cookie("XSRF-TOKEN")
	quiet := client.WithHeader("Sec-Fetch-Site", "")
	pdf := webtest.File{Field: "file", Name: "a.pdf", Content: samples.PDF(samples.Text("account"))}

	send(quiet, "/settings", http.MethodPut, "/settings/cycle", fields{"day": 9}).AssertForbidden()
	quiet.Upload("/api/upload", nil, pdf).AssertForbidden().AssertJSONPath("error", "CSRF token mismatch.")
	client.AssertDatabaseCount("statements", 0)

	quiet = quiet.WithHeader("X-XSRF-TOKEN", token)
	send(quiet, "/settings", http.MethodPut, "/settings/cycle", fields{"day": 9}).AssertOK().AssertFlashMissing("problem")
	quiet.Upload("/api/upload", nil, pdf).AssertOK()
	client.AssertDatabaseCount("statements", 1)
}

// A database from before there was a login gets the table, and keeps what it has.
func TestLoginIsAddedToADatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "before.db")
	client := onDisk(t, path)
	save(t, client, "a", parse(t, client, "account"))
	want := state(t, client)
	for _, sql := range []string{"DROP TABLE users", "DELETE FROM migrations WHERE migration LIKE '%create_users_table'"} {
		if _, err := db.Exec(client.Context(), sql); err != nil {
			t.Fatal(err)
		}
	}

	client = onDisk(t, path)
	client.AssertDatabaseEmpty("users").AssertDatabaseCount("statements", 1)
	if got := state(t, client); len(got.Months) == 0 || len(got.Months) != len(want.Months) || got.Months[0].Total != want.Months[0].Total {
		t.Errorf("months = %+v, want %+v", got.Months, want.Months)
	}
	if version, err := db.SelectOne[int](client.Context(), `SELECT user_version FROM pragma_user_version`); err != nil || version != 2 {
		t.Errorf("the version the earlier app checks is %d, %v", version, err)
	}
	if tables, err := db.SelectOne[int](client.Context(), `SELECT count(*) FROM sqlite_master WHERE name = 'sessions'`); err != nil || tables != 0 {
		t.Errorf("%d session tables in what Backup sends, %v", tables, err)
	}
}

// A login is still good after the app starts again: the key and the session are files.
func TestLoginOutlivesARestart(t *testing.T) {
	dir := t.TempDir()
	path, key := filepath.Join(dir, "data", "dooit.db"), filepath.Join(dir, "sealed", "dooit.key")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	real := laraveltest.Env(map[string]string{"DOOIT_KEY": key, "APP_KEY": "", "SESSION_DRIVER": ""})
	start := func() *laraveltest.Client {
		t.Helper()
		client := tests.GuestOnDisk(t, path, real)
		client.Command("migrate --force").AssertSuccessful()
		return client
	}

	first := start()
	if _, err := owner.Create(first.Context(), "Aina Tester", secret); err != nil {
		t.Fatal(err)
	}
	logIn(first, secret, false).AssertAuthenticated().AssertCookieMissing("remember_web")
	name := config.From(first.Context()).Session.Cookie
	cookie, _ := first.Cookie(name)

	file := services.AppKeyPath(config.NewEnv(map[string]string{"DOOIT_KEY": key}))
	text, err := os.ReadFile(file)
	if err != nil || strings.TrimSpace(string(text)) != config.From(first.Context()).App.Key || !strings.HasPrefix(string(text), "base64:") {
		t.Fatalf("the app key is not the one in %s, %v", file, err)
	}
	if filepath.Dir(file) != filepath.Dir(key) {
		t.Errorf("the app key is in %s, away from the other key", filepath.Dir(file))
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("the app key can be read by others, %v", err)
	}
	if info, err := os.Stat(filepath.Dir(file)); err != nil || info.Mode().Perm() != 0o700 {
		t.Errorf("the folder of the keys can be read by others, %v", err)
	}
	if left, err := os.ReadDir(filepath.Dir(file)); err != nil || len(left) != 1 {
		t.Errorf("%d files next to the app key, %v", len(left), err)
	}
	kept, err := os.ReadDir(filepath.Join(dir, "data", "sessions"))
	if err != nil || len(kept) == 0 {
		t.Fatalf("no session next to the database, %v", err)
	}
	for _, session := range kept {
		if seen, err := os.ReadFile(filepath.Join(dir, "data", "sessions", session.Name())); err != nil || strings.Contains(string(seen), "login_web") {
			t.Errorf("a session can be read without the key, %v", err)
		}
	}

	second := start()
	if config.From(second.Context()).App.Key != config.From(first.Context()).App.Key {
		t.Fatal("the app has a new key after a restart")
	}
	second.SetCookie(name, cookie)
	second.Get("/").AssertOK().AssertInertia("Months/Index").AssertProp("auth.user.name", "Aina Tester")
	second.Get("/api/offline").AssertOK()

	// Without its key the session is worth nothing.
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	third := start()
	third.SetCookie(name, cookie)
	third.WithoutRedirects().Get("/").AssertRedirect("/login")
}

// A key that cannot be made stops the app, instead of one that is lost at the next start.
func TestAppKeyThatCannotBeWritten(t *testing.T) {
	dir := t.TempDir()
	blocked := filepath.Join(dir, "a file")
	if err := os.WriteFile(blocked, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	options := bootstrap.Options()
	options.Env = config.NewEnv(map[string]string{"DOOIT_DB": filepath.Join(dir, "x.db"), "DOOIT_KEY": filepath.Join(blocked, "dooit.key")})
	_, err := laravel.New(options)
	if err == nil || !strings.Contains(err.Error(), "the app key") {
		t.Errorf("err = %v", err)
	}
}
