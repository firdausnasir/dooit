<img src="assets/icon.svg" width="64" height="64" alt="">

# dooit

Upload your credit card and bank statement PDFs and see what each month cost, and how the year looks.

## Run

```sh
docker compose up -d --build
```

Open http://localhost:8787. The database is `./data/dooit.db` on the host.

There is no login, so the app listens on this machine only. To reach it from your phone,
let Tailscale serve it over https to your own devices:

```sh
tailscale serve --bg --https=8443 http://127.0.0.1:8787
```

Then open `https://<machine>.<tailnet>.ts.net:8443`. It has to be https: browsers do not
allow the parts below on a plain http address.

## On a phone

Add it to the home screen: Share, then Add to Home Screen on an iPhone, or Install app in
the menu of Chrome on Android. It then opens full screen, and:

- It opens without the server too, with the last numbers it showed and their time. They are
  kept on the phone. Turn off Offline copy in Settings to remove them.
- On Android, share a PDF from another app to Dooit to add it. An iPhone does not allow this.
- It updates itself when it comes back to the screen.

The layout and colours are the same everywhere, but the parts look like the phone: Liquid Glass
on an iPhone, Material on Android. Both come from Framework7. A desktop uses the iPhone parts.

| Variable | Default | Purpose |
|---|---|---|
| `DOOIT_BIND` | `127.0.0.1` | Host address to listen on |
| `DOOIT_PORT` | `8787` | Host port |
| `DOOIT_UID`, `DOOIT_GID` | `1000` | Owner of `./data` and `./key` |
| `DOOIT_CYCLE_DAY` | `1` | The day of the month a cycle starts on, 1 to 31 |
| `DOOIT_PDF_PASSWORDS` | empty | Passwords for locked PDFs, comma separated |

The last two are read on the first start only. After that, change them in Settings.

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

Spending is sorted into groups by shop name, using the list in `categories.go`. Names it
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

## How it is built

- Go serves a small JSON API and the interface from one binary. The data is in SQLite.
- Every number is worked out from the transactions and kept in memory until something
  changes. Nothing calculated is stored in the database.
- The server sends amounts as finished text. The browser does no arithmetic on money.
- The interface is in `ui`: [Framework7](https://framework7.io) components (MIT) on Preact,
  bundled by esbuild. Use a Framework7 component before writing one. The build includes only
  the components that `ui/src/main.jsx` and `ui/build.mjs` list, and stops above 160 KB
  compressed. Colours and the few own styles are in `ui/src/styles.less`.
- `ui/build.mjs` changes a few parts of Framework7 so that it works with the strict content
  security policy. It stops if an update of Framework7 no longer matches those changes.
- Details open beside the page on a desktop and over it on a phone. A dark modal is
  only for something to finish or confirm.

## Publish the image

On GitHub, open Actions, choose Publish image, then Run workflow. It runs the tests, builds
the image and uploads it to `ghcr.io/firdausnasir/dooit` as `latest` and as the short commit
id. You can type one more tag, such as a version. Nothing is published on a push.

The image holds the program only. The database, the key and the statements stay on your
machine. GitHub makes a new package private: change that in the settings of the package.

## Test

```sh
docker build --target test .
```

To see how fast the numbers are worked out with five years of statements, run
`go test -run xxx -bench .`.

The statements in `testdata` are invented.
