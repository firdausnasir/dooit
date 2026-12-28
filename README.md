<img src="assets/icon.svg" width="64" height="64" alt="">

# dooit

Upload your credit card and bank statement PDFs and see what each month cost, and how the year looks.

## Run

```sh
docker compose up -d --build
```

Open http://localhost:8787. The database is `./data/dooit.db` on the host.

The first visit asks for your name and a password. That makes the one account that can
open the app, and the screen is closed after it. Every later visit asks for the password,
unless the device is remembered. Five wrong passwords in a minute make the login wait.

The app still listens on this machine only. A password is not a reason to put bank
statements on the open internet. To reach it from your phone, let Tailscale serve it over
https to your own devices:

```sh
tailscale serve --bg --https=8443 http://127.0.0.1:8787
```

Then open `https://<machine>.<tailnet>.ts.net:8443`. It has to be https: browsers do not
allow the parts below on a plain http address.

## On a phone

Add it to the home screen: Share, then Add to Home Screen on an iPhone, or Install app in
the menu of Chrome on Android. It then opens full screen, and:

- It opens without the server too, with the last numbers it showed and their time. They are
  kept on the phone. Turn off Offline copy in Settings, or log out, to remove them.
- On Android, share a PDF from another app to Dooit to add it. An iPhone does not allow this.
- It updates itself when it comes back to the screen.

| Variable | Default | Purpose |
|---|---|---|
| `DOOIT_BIND` | `127.0.0.1` | Host address to listen on |
| `DOOIT_PORT` | `8787` | Host port |
| `DOOIT_UID`, `DOOIT_GID` | `1000` | Owner of `./data` and `./key` |
| `SESSION_SECURE_COOKIE` | `true` | Send the login over https only |
| `DOOIT_CYCLE_DAY` | `1` | The day of the month a cycle starts on, 1 to 31 |
| `DOOIT_PDF_PASSWORDS` | empty | Passwords for locked PDFs, comma separated |

The last two are read on the first start only. After that, change them in Settings.

## Login

- Change the password in Settings. Every other device is logged out when you do.
- Log out ends the login on that device, removes the offline copy from it, and ends
  "remember this device" on all of them.
- A forgotten password is set again from a terminal on the server. It asks twice, shows
  nothing you type, and logs every device out:

  ```sh
  docker compose run --rm dooit password:reset
  ```

- There is no email and no second account. Whoever can run commands on the server can get
  in, as they can already read the files.
- After an update from a version that had no login, open the app yourself straight away.
  The first visitor makes the account.
- The browser sends the login over https only, or to `localhost` on the machine itself. On
  a plain http address from another machine the login is not kept, and the page says so.
  Use https, or set `SESSION_SECURE_COOKIE=false` if you accept that risk.
- The login page does not name you, and a refused password reads the same whatever was
  wrong with it.
- Behind Tailscale serve every device looks like one address, so wrong passwords from one
  of them make the login wait for all of them.
- Behind an https proxy, such as Tailscale serve or a Cloudflare tunnel, the proxy has to
  send `X-Forwarded-Proto: https`. Both do. Dooit then sends the browser on to https
  addresses after a login and a logout.
- A new password logs a lost phone out the next time it reaches the server. Until then it
  still shows its offline copy, and nothing can remove that from far away.
- On plain http, the Back button can still show a page after you log out. Close the tab.

## How the number is worked out

- A cycle starts on the 1st, so it is the calendar month. You can choose another day in
  Settings. A cycle is named after the month it ends in: starting on the 25th, 25 May to
  24 June is June.
- A purchase counts on the day you made it, whatever day the card closes. Cards can have
  different closing days.
- A PDF can cover several cards. Each card is saved by its last four digits, and a new one
  is added by itself.
- Refunds are subtracted.
- Card payments and transfers between your own accounts are left out. They are found by
  their description, or by matching the same amount in both accounts within a few days.
  The app asks about a transfer it cannot place, once for each name.
- A month is complete when statements cover every day of it, for every card in use.
- Months are compared card by card over the same days, so a card whose statement is not in
  yet does not look like a saving.
- Each statement is checked against its own printed balances or totals. If they do not
  match, the app says so.

Spending is sorted into groups by shop name, using the list in `ledger/categories.go`. Names it
does not know go to Other. Tap a transaction to move its shop to another group. The choice
holds for every month and for later statements.

A card starts with the name its statement prints, or the bank's name. Open the card and
choose Edit to rename the card or the bank. Statements are still matched by the printed bank
and the last four digits, so renaming never makes a second card.

Uploading the same file again replaces its earlier result.

## Privacy

Nothing leaves the machine. PDFs are held in memory while they are read, then discarded.
Only the transactions are kept, with long numbers cut to their last four digits.

The exception is a statement that cannot be read or does not match its printed balance.
Its text is saved in `data/unmatched`, with long numbers masked, so the parser can be fixed.
That text can include your name and address. It is removed when the statement is deleted
or passes the check. If a statement could not be read at all, delete its file yourself.

Saved PDF passwords are encrypted. The key is a file in `./key`, made with the first
password. Without it the saved passwords cannot be read, but everything else still works.

Your own password is saved as a bcrypt hash, never as text. `./key/app.key` is made on
the first start and seals the login cookies. Each device that is logged in has a file in
`./data/sessions`, sealed with that key. Delete `app.key` and restart to log every device
out. Neither of them is in the database, so a backup holds no login that still works.

## When a statement does not parse

The parser works on layout rather than on templates for each bank, so an unusual layout
may need a fix. This shows what it sees, without saving anything:

```sh
docker compose run --rm -T -v "/path/to/folder:/in:ro" dooit parse -text /in/statement.pdf
docker compose run --rm -T -v "/path/to/folder:/in:ro" dooit parse /in/statement.pdf
```

Add `-password` for a locked file. Scanned statements are not supported.

## Backup

Settings, Your data, Backup downloads the whole database. To go back to a copy:

```sh
docker compose stop
rm -f data/dooit.db-wal data/dooit.db-shm
cp /your/backup/dooit-2026-12-28.db data/dooit.db
docker compose start
```

Spreadsheet, in the same place, downloads every transaction as CSV. Its Spent column adds
up to the totals in the app.

Copy `./key` too if you want to keep the saved passwords, but store it somewhere else.

The backup includes your name and the hash of your password, so the copy opens with the
same password. Keep it as carefully as the statements. `./data/sessions` is not worth
copying: without it you only log in again.

## How it is built

- [Laravel for Go](https://laravel.com/go/docs) works out what each screen shows and answers every
  change. The data is in SQLite.
- `statement` reads PDFs, `imports` saves them, `ledger` works out the months and `vault` seals
  the passwords. `handlers` has one package for each part of the app.
- Every number is worked out from the transactions and kept in memory until something
  changes. Nothing calculated is stored in the database.
- The server sends amounts as finished text. The browser does no arithmetic on money.
- The interface is in `resources/js`: [Vue](https://vuejs.org) pages that
  [Inertia](https://inertiajs.com) fills with what the server sends. There is no second API to
  keep in step with the screens.
- The parts come from [shadcn-vue](https://www.shadcn-vue.com) (MIT), as in Laravel's Vue starter
  kit, with [Tailwind CSS](https://tailwindcss.com). They are in `resources/js/components/ui`. Add
  another with `npx shadcn-vue@latest add <name>` before writing one. The colours are in
  `resources/css/app.css`.
- The look is a stage: a month stands in a dark room with its number as large as the screen
  allows, and the light in the room is lime when the month cost less than the one before it and
  coral when it cost more. Under it, the month is a mosaic of its groups and a wallet of its
  cards. The two eyes of the logo watch, and shut while a password is typed. The fonts are
  [Bricolage Grotesque](https://github.com/ateliertriay/bricolage),
  [Instrument Serif](https://github.com/Instrument/instrument-serif) and
  [Geist Mono](https://github.com/vercel/geist-font) (all OFL-1.1), built into the app so
  that no page asks another host for anything.
- The login is Laravel's own: one row in `users`, a session, and a "remember" cookie. The
  `owner` package makes sure there is only ever one account.
- `public/sw.js` keeps the pages on the device and takes shared PDFs on Android. It removes
  them when the server says that nobody is logged in.
- A drawer on a phone, or a window on a desktop, is only for something to finish or confirm.

## Publish the image

On GitHub, open Actions, choose Publish image, then Run workflow. It runs the tests, builds
the image and uploads it to `ghcr.io/firdausnasir/dooit` as `latest` and as the short commit
id. You can type one more tag, such as a version. Nothing is published on a push.

The image holds the program and its interface only. The database, the key and the statements stay on your
machine. GitHub makes a new package private: change that in the settings of the package.

## Run it without Docker

You need Go 1.27, Node.js, `poppler-utils` and `qpdf`.

```sh
npm ci && npm run build
go run . start
```

`start` brings the database up to date and then serves the app. `go run . list` shows every
command. While you work on the interface, `npm run watch` builds it again after every change.

## Test

```sh
docker build --target test .
npm run types:check && npm run check
```

To see how fast the numbers are worked out with five years of statements, run
`go test -run xxx -bench . ./tests/feature`.

The statements in `tests/samples/testdata` are invented.
