// Dooit reads bank and credit card statement PDFs and shows what you spent each month.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	log.SetFlags(log.LstdFlags | log.LUTC)
	command := "serve"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}
	var err error
	switch command {
	case "serve":
		err = serve()
	case "parse":
		err = parseCommand(os.Args[2:])
	case "health":
		err = healthCheck()
	default:
		err = fmt.Errorf("unknown command %q. Use serve, parse or health", command)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func env(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

func savedPasswords() []string {
	var out []string
	for _, p := range strings.Split(os.Getenv("DOOIT_PDF_PASSWORDS"), ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// firstStart takes the cycle day and passwords from the environment once. After
// that they are changed in Settings.
func firstStart(ctx context.Context, app *server) error {
	const done = "started"
	if value, err := app.store.Setting(ctx, done); err != nil || value != "" {
		return err
	}
	day := env("DOOIT_CYCLE_DAY", "1")
	if _, err := parseCycleDay(day); err != nil {
		return fmt.Errorf("DOOIT_CYCLE_DAY: %w", err)
	}
	if err := app.store.SetSetting(ctx, settingCycleDay, day); err != nil {
		return err
	}
	for _, p := range savedPasswords() {
		if err := app.vault.save(ctx, "", p); err != nil {
			return err
		}
	}
	return app.store.SetSetting(ctx, done, time.Now().UTC().Format(time.RFC3339))
}

func serve() error {
	syscall.Umask(0o077) // the database is readable by its owner only
	path := env("DOOIT_DB", "data/dooit.db")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	store, err := openStore(path)
	if err != nil {
		return err
	}
	defer store.Close()
	app := &server{
		store:     store,
		vault:     vault{store, env("DOOIT_KEY", "key/dooit.key")},
		today:     today,
		unmatched: filepath.Join(filepath.Dir(path), "unmatched"),
	}
	if err := firstStart(context.Background(), app); err != nil {
		return err
	}

	server := &http.Server{
		Addr:              env("DOOIT_ADDR", ":8787"),
		Handler:           app.handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       2 * time.Minute,
		WriteTimeout:      3 * time.Minute,
		IdleTimeout:       2 * time.Minute,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	}()
	log.Printf("listening on %s, database %s", server.Addr, path)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func healthCheck() error {
	client := http.Client{Timeout: 3 * time.Second}
	addr := env("DOOIT_ADDR", ":8787")
	res, err := client.Get("http://127.0.0.1" + addr[strings.LastIndex(addr, ":"):] + "/healthz")
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("health check returned %s", res.Status)
	}
	return nil
}

// parseCommand prints what the parser sees without saving anything.
func parseCommand(args []string) error {
	flags := flag.NewFlagSet("parse", flag.ExitOnError)
	raw := flags.Bool("text", false, "print the extracted text, with long numbers masked")
	accountType := flags.String("type", "", "credit or debit (default: detect)")
	password := flags.String("password", "", "PDF password")
	flags.Parse(args)
	if flags.NArg() != 1 {
		return errors.New("usage: dooit parse [-text] [-type credit|debit] [-password x] statement.pdf")
	}
	pdf, err := os.ReadFile(flags.Arg(0))
	if err != nil {
		return err
	}
	passwords := savedPasswords()
	if *password != "" {
		passwords = append(passwords, *password)
	}
	text, _, err := extractText(context.Background(), pdf, passwords)
	if err != nil {
		return err
	}
	if *raw {
		fmt.Println(maskText(text))
		return nil
	}
	st, err := parseStatement(text, *accountType)
	if err != nil {
		return err
	}
	fmt.Printf("%s %s %s, %s to %s, verified: %t\n", st.Bank, st.Type, st.Last4, st.Start.Format(dateFormat), st.End.Format(dateFormat), st.Verified)
	for _, r := range st.Rows {
		fmt.Printf("%s %12s  %-6s  %-4s  %s\n", r.Date.Format(dateFormat), decimal(r.Cents), r.Direction, r.Last4, r.Description)
	}
	return nil
}
