---
name: inertia-frontend
description: Builds the Inertia v3, Vue, TypeScript and Tailwind interface of this Laravel for Go application. Use when creating or editing files under resources/js/, resources/css/, resources/views/ or public/, or when wiring Inertia responses and shared props.
---

# Inertia Frontend (Vue + TypeScript + Vite Plus)

Read `<docs>/inertia.md` (find `<docs>` with `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) for the server side: rendering, optional and scroll props, flash data, error pages and testing. For the browser side (`@inertiajs/vue3`, `router`, `<Link>`, `<InfiniteScroll>`), use https://inertiajs.com/docs/v3. Its server examples are in Laravel PHP, so always check the installed `<docs>/inertia.md` for the Go API.

## Layout

- `resources/js/app.ts`: the entry point.
- `resources/js/pages/`: `inertia.Render("Cards/Show", ...)` shows `pages/Cards/Show.vue`. `pages/Error.vue` is the error page.
- `resources/js/layouts/AppLayout.vue`: the menu, the file input, the dialogs and the messages. It stays while pages change. `AuthLayout.vue` is the screen around the pages under `pages/Auth/`, which have no menu.
- `resources/js/components/`: the app's own parts. `MonthStage` is the month's number, and it is the first thing on the home screen and on a month. `MonthReel` is the bars inside it that lead to the other months, with the year's total and the average month under them. `Mosaic` is where the month went, and `Wallet` is which card paid, as a list. `PayCard` draws one card as plastic at the top of that card's own pages, `Eyes` is the two eyes of the logo, and `Scan` is a statement being read. `Band` is the small stage at the top of a page that has no number of its own, with one sentence in Dooit's voice. `Row` and `Rows` make the lists on every other screen, `Split` is the body of every one of those screens, and `Modal` is a drawer on a phone and a window on a desktop.
- `resources/js/components/ui/`: shadcn-vue parts. Add one with `npx shadcn-vue@latest add <name>` before writing your own.
- `resources/js/types.ts`: what the server sends. It has to match `ledger/report.go`.
- `resources/js/lib/`: `act.ts` sends changes, `dialogs.ts` opens dialogs, `files.ts` uploads, `fresh.ts` and `offline.ts` keep the app up to date.
- `resources/views/app.html`: the document around every page. It preloads the font, so that text does not change size after it is shown. It is built into the Go binary.

## Rules

- Pass only the props that the page needs. Amounts and dates are finished text: the browser does no arithmetic on money.
- Send a change with `act(change, undo?)`, or with `send(change)` when the caller shows the problem itself. Do not call `fetch` for a change to what the screens show.
- In the handler, return `state.After(r, err, "Message")`. It goes back to the screen, which shows the new numbers.
- Open dialogs with `show`, `choose` or `confirm` from `lib/dialogs.ts`. There is one at a time.
- Use `<Link>` for pages, and a plain `<a download>` for files.
- The colours are tokens in `resources/css/app.css`. Do not create a `tailwind.config.js`, and do not write colours into components.
- Who Dooit is: a frank friend with two eyes on your duit. The eyes of the logo are alive (`Eyes`): they follow the pointer, and shut while a password is typed. Use them where Dooit speaks or waits: an empty screen, a question, a file being read. Do not add a second mascot.
- What Dooit is for: one number, what a month cost. It stands on the stage (`stage`, with `aurora` inside it), a dark room in both themes. The light in the room is the verdict, set with `data-mood`: `less` is lime, `more` is pink, and no value is pale blue. The three are a third of the colour wheel from each other (OKLCH hue 120, 0 and 240): lime is Dooit's own, and the other two follow from it. Do not pick a verdict colour by eye, and keep away from orange, which is another product's colour. A screen has one stage at most, and nothing on a screen is larger than its number.
- Around the stage the page is paper by day and night by night: `bg-background`, and `panel` for a box on it. `neon` is Dooit's own lime: the main button, the month that is open, and a month that cost less. `bg-mood` and `text-mood` take the colour of the stage they are in.
- Colour has four jobs, in this order, and nothing else gets one. First, ink and paper are nearly everything, and more ink means more money: the largest tile of `Mosaic` is the darkest. Second, the light of the stage is the verdict. Third, lime away from the stage is the one thing to press on a screen, and Dooit's eyes. Fourth, pink in a small place (`flag`) is a thing that needs a look, such as a missing statement. A group of spending and a card have no colour of their own: an icon and a name tell them apart.
- Home and a month are one page, `Months/Show`, and `Months/Index` is only the welcome before the first statement. Every part of `MonthStage` has a fixed height and is there on every month, with other words when it has nothing to say, so that a button never moves when the month changes. Keep it that way: do not put a part of the stage behind `v-if`. `Amount` takes `room`, the longest number it will show, so the size of the digits stays the same too.
- Every page is as wide as the menu: `main` in `AppLayout` sets the width, and the menu has the same one. Do not give a page a `max-w-*` of its own. A page that is not a month puts its body in `Split`: what the page is about goes in `#aside` (a `Band`, a stage or a `PayCard`), and its lists go in the default slot. On a desktop the two stand side by side, so a row is never a whole screen long, and on a phone they are one column.
- A list that can grow, such as cards, is a list of rows and not a row of pictures. It has to read the same with two and with twenty.
- There is one font, Inter, for every word and every number, because it is easy to read. Do not add a second typeface, and do not use `font-mono`, a condensed width or italics for effect. Weight and size say what matters: a heading is `font-bold` or `font-extrabold`, and `voice` is Dooit talking, in semibold: a month's name, and the one sentence of a `Band`. A number that stands in a column has `tabular-nums`. The classes `eyebrow` (a small label), `amount` (a number in a list), `leader` (the dots between a name and its amount), `glass` (the menu) and `frost` (a chip on the stage) are in `resources/css/app.css`.
- Letters and digits keep the room their font gives them. Do not add `tracking-tight` or a negative `tracking-[…]`: the font file sets large type closer by itself, and digits that touch are hard to read. The exceptions are `voice` and the headlines of `Welcome` and `AuthLayout`. The wide spacing of `eyebrow` stays.
- Show an amount with `Amount`. It rolls the digits when the number changes, and it only moves text that the server sent. Each digit stands in a slot as wide as a zero, and the size of the type comes from the widths in `WIDE`, so the number never reaches past the stage. Measure again when the font or the slot changes.
- A month page moves to another month with `STAY` from `lib/text.ts` (`replace`, `preserve-state` and `preserve-scroll`), so the page stays: the digits roll on, the tiles move and the light changes colour. Every other link to a page has `view-transition`. Give the same `viewTransitionName` (from `sharedName` in `lib/text.ts`) to a thing and to what it becomes on the next page, such as a tile and the top of its list. A name may be on a page once.
- Animate `transform` and `opacity` only, with `--ease-out`. The tiles of `Mosaic` and the bars of `MonthReel` are the exception: they change size when the month changes. `app.css` stops every animation for people who ask for reduced motion, so do not add a second check.
- The security header is `default-src 'self'`. An inline script, a `style` attribute in HTML, a `data:` image or a file from another host is blocked. `:style` in Vue works, because it goes through script.
- `public/sw.js` keeps every page that `/api/offline` lists. Add a new page to `handlers/offline` when it should open without the server.

## Verification Commands

```sh
npm run types:check   # vue-tsc
npm run check         # lint and format (npm run check:fix to fix)
npm run build         # production build
```
