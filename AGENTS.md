# Dooit

Dooit is a Laravel for Go application with a Vue and Inertia interface. It lists the bills and subscriptions that are left to pay in each pay cycle, and says how much to put into each savings pool.

## Project Layout

- `bootstrap/app.go`: application options, configuration, middleware and error answers.
- `routes/`: `web.go` is every screen and every change made on one. `api.go` is the offline list and the hints that forms ask for while a value is typed. `bare.go` is the health check.
- `handlers/`: one package for each resource.
- `cycle/`: where a pay cycle starts and ends, and what day it is in Malaysia.
- `bills/`: due dates, ticks, and saving a bill.
- `pools/`: what a pool asks for, money put in, skips, corrections and undo.
- `book/`: reads both for the screens, and runs every change to them.
- `view/`: turns them into the props of a screen, as finished text. `resources/js/types.ts` has the same names.
- `metric/`: counts what was kept up to date in the last cycle that ended.
- `settings/`: the owner's settings, by name.
- `owner/`: the one account that may log in, with a password or a passkey.
- `models/`, `database/migrations/`, `services/`, `commands/`: as in every Laravel for Go application.
- `support/`: money, words for dates and amounts, reasons for the owner, security headers, compression and the built files.
- `handlers/home/`: the first screen, at `/`: every bill, and the pools under them. There is no other list of bills. `/bills` leads to it.
- `resources/js/`, `resources/css/`: the interface. Its build goes to `public/build`.
- `resources/js/components/ui/`: shadcn-vue parts, from its command line tool.
- `public/`: files that keep their name, with the service worker `sw.js`.
- `tests/feature/`: tests that use `tests.New(t)`, which is logged in as the owner. `tests.Guest(t)` is nobody. `tests.OnDisk` has a database file, for tests with two requests at once or a restart.

## Commands

- Run tests: `docker build --target test .`, or `go test ./...`
- Run app commands: `go run . <command>` (such as `start`, `metric`, `health`, `route:list`)
- Vet and format Go: `go vet ./...` and `gofmt -w .`
- Build the interface: `npm run build`, or `npm run watch` while working on it
- Check the interface: `npm run types:check` and `npm run check`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks. Use the `writing-laravel-go-apps` skill to find the docs for the installed `go.laravel.com` version.
- Money is integer cents parsed from exact decimal text, next to a currency code. Never use a float. Amounts reach the browser as finished text. The one exception is `resources/js/lib/cents.ts`, which reads a typed amount to show its effect before it is saved. It must read text exactly as `support/money` does.
- Names, notes and amounts are private. Never log them, and never put real ones in a test.
- A date is a calendar date in Malaysia: take today from `cycle.Today`. A moment, such as `ticked_at`, is UTC.
- Every change to what the screens show goes through `book.Book.Write`, or the app keeps showing the old numbers. A handler calls it through `state.Write`.
- Due dates are worked out from the bill. A repeat is a number of days, weeks or months, with set days of a month in `repeat_on` and what a weekend does in `weekend`. `starts_on` and `due_day` are the plain dates, before a weekend moves them (`bills/schedule.go`). An end after a number of times is saved as a date. Only a date that something happened to has a row in `dues`, so do not count unpaid dates with SQL. An edit first writes down the payments that were assumed (`settle`), because it must never change the past.
- The end of a cycle must never hide a bill. `view.Bills` puts the next date of every bill that is done, or due later, in `ahead`. `soon` marks the ones of the next seven days.
- The owner gives a pool a date, and the app counts the cycles to it. Never ask the owner for a number of cycles. `by_on` is that date, as it was typed. The money is shared between cycles, never days: the cycle that holds `by_on` is the last one, and the pool is over when that cycle is.
- Every change to a pool raises its version, and every request that puts money in, changes an amount, corrects the balance or skips sends `seen`: the version and the cycle that the screen showed. An old `seen` is refused and changes nothing. A row of a pool is marked as gone, not deleted, so that Undo is exact.
- A request can arrive twice. A new bill or pool carries a form key, and a tick has a unique index, so the second one adds nothing.
- Undo comes from the server, in the message: `toast.undo` is the request that takes the change back.
- One owner logs in with a password, through Laravel's own `auth` package. Every route in `web.go` and `api.go` needs the login, except `/setup` and `/login`. A new route goes inside the group that has `auth.Authenticate`. The `owner` package is the only place that makes or changes the account.
- A guest must never get the numbers: `state.Shared` gives a guest none, and `public/sw.js` removes the saved pages when the server shows the login.
- Keep the checks in `support/security` next to Laravel's token check, and do not add Laravel's default CORS middleware.
- A guest learns nothing about the account: the login page does not name the owner, and every refused login is worded the same way. The login cookie is sent over https only, unless `SESSION_SECURE_COOKIE=false`.
- The app sits behind an https proxy, so it trusts `X-Forwarded-Proto` and nothing else from a proxy. Do not trust `X-Forwarded-For`: the login counts wrong passwords by address.
- `login.Asked` stands before `auth.Authenticate` and sends a guest to the login without remembering the address, unless a person opened that address. Without it, a file the browser asks for by itself becomes the page after the login.
- A passkey is checked by `go-webauthn` in `owner/passkeys.go`, and never by hand. What was asked stays in the session and is used up by one answer. Adding one needs the password. The login offers a passkey whether there is one or not, and its question names none. `password:reset` removes them all.
- Never log a password, a hash or a token. A console prompt repeats a refused answer, so check a typed password in the command itself.
- The app key is a file in the key folder, and sessions are files next to the database. Neither goes into the database: a copy of the database alone must not give away the login.
- Migrations only move forward, and must open the databases that people already have. `2026_12_29_000000_start_over` dropped the data of an earlier version by the owner's decision. Nothing else may drop or empty a table.
- SQLite leaves deleted text in its file. `commands.Clean` takes it out, on the first start after that migration.
- Pages get everything from Inertia props. A change goes to a `web.go` route and answers with `state.After`, which returns to its screen with the new numbers and a message, or with `state.To`, which leads to another screen.
- The security header allows files from this app only: no inline scripts or styles in HTML, and nothing from another host.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps`: finding the framework docs, application structure, handlers and Go style.
- `database-and-models`: models, queries and migrations.
- `inertia-frontend`: Vue pages, components, styles and the service worker.
- `testing-laravel-go-apps`: feature tests.
- `upgrading-laravel-go`: moving to a newer `go.laravel.com`.
