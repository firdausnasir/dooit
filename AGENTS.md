# Dooit

Dooit is a Laravel for Go application with a Vue and Inertia interface. It reads bank and credit card statement PDFs and shows what each month cost.

## Project Layout

- `bootstrap/app.go`: application options, configuration, middleware and error answers.
- `routes/`: `web.go` is every screen and every change made on one. `api.go` is uploads, downloads and the offline list. `bare.go` is the health check.
- `handlers/`: one package for each resource.
- `statement/`: reads a PDF into transactions.
- `imports/`: saves a statement, once.
- `ledger/`: works out months, comparisons and questions from the transactions.
- `vault/`: seals PDF passwords with a key outside the database.
- `settings/`: the owner's settings and answers.
- `owner/`: the one account that may log in.
- `models/`, `database/migrations/`, `services/`, `commands/`: as in every Laravel for Go application.
- `support/`: money, security headers, compression and the built files.
- `resources/js/`, `resources/css/`: the interface. Its build goes to `public/build`.
- `resources/js/components/ui/`: shadcn-vue parts, from its command line tool.
- `public/`: files that keep their name, with the service worker `sw.js`.
- `tests/feature/`: tests that use `tests.New(t)`, which is logged in as the owner. `tests.Guest(t)` is nobody. `tests/samples/` holds invented statements.

## Commands

- Run tests: `docker build --target test .`, or `go test ./...` with `poppler-utils` and `qpdf` installed
- Run app commands: `go run . <command>` (such as `start`, `parse`, `health`, `route:list`)
- Vet and format Go: `go vet ./...` and `gofmt -w .`
- Build the interface: `npm run build`, or `npm run watch` while working on it
- Check the interface: `npm run types:check` and `npm run check`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks. Use the `writing-laravel-go-apps` skill to find the docs for the installed `go.laravel.com` version.
- Money is integer cents parsed from exact decimal text, next to a currency code. Never use a float. Amounts reach the browser as finished text.
- Every change to what the screens show goes through `ledger.Book.Write`, or the app keeps showing the old numbers.
- Statement text is private. Never log it, and never put a real statement in a test.
- One owner logs in with a password, through Laravel's own `auth` package. Every route in `web.go` and `api.go` needs the login, except `/setup` and `/login`. A new route goes inside the group that has `auth.Authenticate`. The `owner` package is the only place that makes or changes the account.
- A guest must never get the numbers: `state.Shared` gives a guest none, and `public/sw.js` removes the saved pages when the server shows the login.
- Keep the checks in `support/security` next to Laravel's token check, and do not add Laravel's default CORS middleware.
- A guest learns nothing about the account: the login page does not name the owner, and every refused login is worded the same way. The login cookie is sent over https only, unless `SESSION_SECURE_COOKIE=false`.
- The app sits behind an https proxy, so it trusts `X-Forwarded-Proto` and nothing else from a proxy. Do not trust `X-Forwarded-For`: the login counts wrong passwords by address.
- `login.Asked` stands before `auth.Authenticate` and sends a guest to the login without remembering the address, unless a person opened that address. Without it, a file the browser asks for by itself becomes the page after the login.
- Never log a password, a hash or a token. A console prompt repeats a refused answer, so check a typed password in the command itself.
- The app key is a file next to the vault key, and sessions are files next to the database. Neither goes into the database, because Backup sends that whole file.
- Migrations only move forward, and must open the databases that people already have.
- Pages get everything from Inertia props. A change goes to a `web.go` route and answers with `state.After`, which returns to its screen with the new numbers and a message.
- The security header allows files from this app only: no inline scripts or styles in HTML, and nothing from another host.
- Month addresses start with `/months/`. A wildcard at the root would collide with the other routes.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps`: finding the framework docs, application structure, handlers and Go style.
- `database-and-models`: models, queries and migrations.
- `inertia-frontend`: Vue pages, components, styles and the service worker.
- `testing-laravel-go-apps`: feature tests.
- `upgrading-laravel-go`: moving to a newer `go.laravel.com`.
