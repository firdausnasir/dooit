<img src="assets/icon.svg" width="64" height="64" alt="">

# dooit

See which bills and subscriptions are left to pay in this pay cycle, and how much to put into
each savings pool to reach its goal in time.

## Run

```sh
docker compose up -d --build
```

Open http://localhost:8787. The database is `./data/dooit.db` on the host.

The first visit asks for your name and a password. That makes the one account that can
open the app, and the screen is closed after it. A device that logs in stays logged in,
until you log out or change the password. Five wrong passwords in a minute make the login
wait.

The app still listens on this machine only. A password is not a reason to put what you pay
and save on the open internet. To reach it from your phone, let Tailscale serve it over
https to your own devices:

```sh
tailscale serve --bg --https=8443 http://127.0.0.1:8787
```

Then open `https://<machine>.<tailnet>.ts.net:8443`. It has to be https: browsers do not
allow the parts below on a plain http address.

| Variable | Default | Purpose |
|---|---|---|
| `DOOIT_BIND` | `127.0.0.1` | Host address to listen on |
| `DOOIT_PORT` | `8787` | Host port |
| `DOOIT_UID`, `DOOIT_GID` | `1000` | Owner of `./data` and `./key` |
| `SESSION_SECURE_COOKIE` | `true` | Send the login over https only |

## On a phone

Add it to the home screen: Share, then Add to Home Screen on an iPhone, or Install app in
the menu of Chrome on Android. It then opens full screen, and:

- It opens without the server too, with the last numbers it showed and their time. You can
  look, but not change anything. The pages are kept on the phone until you log out.
- It updates itself when it comes back to the screen.

## Login

- Change the password in Settings. Every other device is logged out when you do.
- Add a passkey in Settings to log in with your face, your finger or the code of your
  device. It asks for the password once. The password keeps working.
- A passkey works only on the address where you added it. Opened by another name, Dooit
  needs another passkey. It needs https and a name: an IP address cannot have one.
- A new password in Settings does not remove a passkey. When you lose a device, delete its
  passkey in Settings and change the password.
- Log out ends the login on that device, removes the saved pages from it, and ends
  the login that is kept on all of them.
- A forgotten password is set again from a terminal on the server. It asks twice, shows
  nothing you type, logs every device out, and removes every passkey:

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
  still shows its saved pages, and nothing can remove them from far away.
- On plain http, the Back button can still show a page after you log out. Close the tab.

## Bills and subscriptions

- A cycle starts on the 1st, so it is the calendar month. Choose another day in Settings,
  such as payday. Starting on the 25th, a cycle runs from 25 December to 24 January. A month
  that is too short for the day starts its cycle on its last day.
- Enter a bill once, with its next due date and how often it comes. A bill due on the 31st
  is due on the last day of a shorter month, and on the 31st again after it.
- Tick a bill when it is paid. Until then it stays under Left to pay, also in later cycles,
  where it is overdue. Several old payments of a bill are ticked together.
- A bill that pays by itself is assumed paid on its due date. If it was not, choose Not
  paid? and that one date waits for a tick.
- Leave the amount empty when it varies. The total then says how many bills vary.
- Changing a bill never changes what was paid before.

## Savings pools

- A pool is a name for money you put aside. Dooit moves no money: do that at your bank, then
  tap the amount in the app.
- With a goal and a date, a pool asks for the same amount in every cycle that is left. Put in
  less, more, or skip a cycle, and the cycles after it are worked out again.
  After a skip, the app says what the next cycle will ask for.
- Correct the balance when the real one is different, for example after you took money out.
- A pool without a goal or a date only keeps its balance.
- Every message has an Undo. Later on, remove an amount in the history of the pool.

## Is it kept up to date?

This counts the bills that were ticked and the pools that were filled or skipped in the last
cycle that ended. It prints counts and dates, never a name or an amount:

```sh
docker compose exec dooit dooit metric
```

## Privacy

Nothing leaves the machine. Names, notes and amounts are in the database only, and are never
written to the log.

Your own password is saved as a bcrypt hash, never as text. `./key/app.key` is made on
the first start and seals the login cookies. Each device that is logged in has a file in
`./data/sessions`, sealed with that key. Delete `app.key` and restart to log every device
out. Neither of them is in the database, so a copy of the database alone does not give away
the login.

## Backup

Stop the app, copy the `data` and `key` folders together, and start it again:

```sh
docker compose stop
cp -a data key /your/backup/
docker compose start
```

A copy made while the app runs can miss the last changes. To go back to a copy, stop the app,
put both folders in place of the ones that are there, and start it. The copy opens with the
password it had, so keep it as carefully as the app itself.

## Update from the version that read statements

**The first start of this version deletes everything that the earlier one saved**: cards,
statements, transactions, PDF passwords and settings. The app cannot bring them back, so copy
the `data` and `key` folders first if you may want them. Your login stays. The password is the
same, and a device that was logged in still is.

After the update, delete these by hand. Nothing uses them any more:

- `data/unmatched`, which can hold text from old statements.
- `key/dooit.key`, which sealed the PDF passwords. Do **not** delete `key/app.key`.
- `DOOIT_CYCLE_DAY` and `DOOIT_PDF_PASSWORDS`, if your compose file still sets them.

The earlier version cannot open the new database. To go back to it, put back the folders that
you copied before the update.

## How it is built

- [Laravel for Go](https://laravel.com/go/docs) works out what each screen shows and answers every
  change. The data is in SQLite.
- `cycle` knows where a cycle starts and ends, `bills` works out due dates, and `pools` works out
  what each pool asks for. `book` reads them for a screen, and `view` turns them into finished
  text. `handlers` has one package for each part of the app.
- Due dates and balances are worked out, and kept in memory until something changes. The
  database has a row for a due date only when something happened to it.
- The server sends amounts as finished text. The browser only reads an amount to show what it
  would change, while you type it.
- The interface is in `resources/js`: [Vue](https://vuejs.org) pages that
  [Inertia](https://inertiajs.com) fills with what the server sends. There is no second API to
  keep in step with the screens.
- The parts come from [shadcn-vue](https://www.shadcn-vue.com) (MIT), as in Laravel's Vue starter
  kit, with [Tailwind CSS](https://tailwindcss.com). They are in `resources/js/components/ui`. Add
  another with `npx shadcn-vue@latest add <name>` before writing one. The colours are in
  `resources/css/app.css`.
- There is one font, [Inter](https://github.com/rsms/inter) (OFL-1.1), for every word and every
  number. It is built into the app, so that no page asks another host for anything.
- The login is Laravel's own: one row in `users`, a session, and a "remember" cookie. The
  `owner` package makes sure there is only ever one account.
- `public/sw.js` keeps the pages on the device. It removes them when the server says that nobody
  is logged in.

## Publish the image

On GitHub, open Actions, choose Publish image, then Run workflow. It runs the tests, builds
the image and uploads it to `ghcr.io/firdausnasir/dooit` as `latest` and as the short commit
id. You can type one more tag, such as a version. Nothing is published on a push.

The image holds the program and its interface only. The database and the key stay on your
machine. GitHub makes a new package private: change that in the settings of the package.

## Run it without Docker

You need Go 1.27 and Node.js.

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

The bills and pools in the tests are invented.
