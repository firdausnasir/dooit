---
name: inertia-frontend
description: Builds the Inertia v3, Vue, TypeScript and Tailwind interface of this Laravel for Go application. Use when creating or editing files under resources/js/, resources/css/, resources/views/ or public/, or when wiring Inertia responses and shared props.
---

# Inertia Frontend (Vue + TypeScript + Vite Plus)

Read `<docs>/inertia.md` (find `<docs>` with `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) for the server side: rendering, optional and scroll props, flash data, error pages and testing. For the browser side (`@inertiajs/vue3`, `router`, `<Link>`), use https://inertiajs.com/docs/v3. Its server examples are in Laravel PHP, so always check the installed `<docs>/inertia.md` for the Go API.

## Layout

- `resources/js/app.ts`: the entry point. It also puts the focus on the title of a new page, or on the field with `data-start`.
- `resources/js/pages/`: `inertia.Render("Bills/Show", ...)` shows `pages/Bills/Show.vue`. `pages/Error.vue` is the error page.
- `resources/js/layouts/AppLayout.vue`: the menu, the windows and the messages. It stays while pages change. `AuthLayout.vue` is the screen around the pages under `pages/Auth/`, which have no menu.
- `resources/js/types.ts`: what the server sends. The Go structs that fill the props have to match it.
- `resources/js/components/`: the app's own parts.
  - Stages: `CountStage` is how many bills are left, and is the top of the first screen. `PoolStage` is what is still to put in, and `Band` is the small stage of one bill, one pool or the cycle.
  - Presses: `Tick` is the ring of a bill, and `BillAction` picks between the ring, "Not paid?" and "Undo". `PutButton` and `OtherAmount` are the presses of a pool.
  - Lists: `Rows` and `Row` are every plain list. `BillRow` is a bill on a phone, with its date in a `DateTile`, `BillTable` is all bills on a desktop, `GroupHead` is the heading of a group of bills on both, and `PoolRow` is a pool everywhere. `Savings` is the pools under the bills.
  - Pages: `Split` is the body of a desktop page. `BillsDesk` and `PoolsDesk` put a bill, a pool or a form beside the whole list.
  - Forms: `FormFrame` with `TextField`, `MoneyField`, `PasswordField` and `Choice`.
- `resources/js/components/windows/`: one file for each window, on top of `Modal`, which is a drawer on a phone and a window on a desktop.
- `resources/js/components/ui/`: shadcn-vue parts. Add one with `npx shadcn-vue@latest add <name>` before writing your own.
- `resources/js/lib/`: `act.ts` sends changes, `save.ts` is the same for a window or a form, `settle.ts` is what a list does after a press, `dialogs.ts` opens windows, `drafts.ts` keeps a half-typed form, `cents.ts` is the only arithmetic on money, `wide.ts` says phone or desktop, and `fresh.ts` and `offline.ts` keep the app up to date.
- `resources/views/app.html`: the document around every page. It preloads the font, so that text does not change size after it is shown. It is built into the Go binary.

## Who Dooit is

- A frank friend with two eyes on your duit. The eyes of the logo are alive (`Eyes`): they follow the pointer, and shut while a password is typed. Use them where Dooit speaks or waits: an empty screen, the login, a stage. Do not add a second mascot.
- Bills come first, pools second. The first screen (`Bills/Index`, at `/`) has every bill on it: Overdue, To pay, Coming up, Later, Done. The pools stand under them on a phone and beside them on a desktop, in small type and with quiet buttons. Never put a pool, or a sum of pools, above a bill.
- The end of a cycle never hides a bill. "Coming up" and "Later" have the next date of every bill that has nothing to pay now, in this cycle or after it. "Coming up" is the next seven days. When the cycle is clear, the count is about the bills due in the next seven days.
- Dooit answers one question: what is left to pay. The count of bills is the hero. It stands on the stage (`stage`, with `Aurora` inside it), a dark room in both themes. A screen has one stage at most, and nothing on it is larger than its number.
- He sees what is what before he reads. Each group of bills is a box of its own with its own heading, and the groups go from loud to quiet: `Look` in `lib/bills.ts`. Overdue is pink with a pink edge. To pay and Coming up have a date leaf in full ink, a large name and a large amount. Later has a grey leaf and a grey ring. Done has a check, grey text and no filled box. Never put two groups in one box, and never let a button on a quiet row, such as Undo, be louder than the row.
- Few words. A row says what it is, when, and how much. Do not explain what the screen already shows.
- Dooit keeps the record and moves no money, so a press is in the words of something already done: "I put in 200.00", "Mark paid".

## Colour

Colour has four jobs, in this order, and nothing else gets one.

1. Ink and paper are nearly everything: `bg-background`, and `panel` for a box on it.
2. The light of the stage is the verdict, set with `data-mood`: `less` is lime (nothing left), `more` is pink (something is overdue), and `calm` is pale blue (no verdict). The three are a third of the colour wheel from each other (OKLCH hue 120, 0 and 240). Do not pick a verdict colour by eye, and keep away from orange, which is another product's colour.
3. Lime away from the stage (`neon`) is the one thing to press on a screen, a ring that was just ticked, and Dooit's eyes. When something is overdue, "Catch up" is lime and "Add a bill" is quiet.
4. Pink in a small place (`flag`) is a thing that needs a look: overdue, or a date that passed. It always has a word next to it.

The colours are tokens in `resources/css/app.css`. Do not create a `tailwind.config.js`, and do not write colours into components.

## Type

- One font, Inter, for every word and every number. Do not add a second typeface, and do not use `font-mono`, a condensed width or italics for effect. Weight and size say what matters.
- Letters and digits keep the room their font gives them. Do not add `tracking-tight` or a negative `tracking-[…]`: the font file sets large type closer by itself, and digits that touch are hard to read. The wide spacing of `eyebrow` and `flag` stays.
- A number in a column has `tabular-nums`. Show an amount in a list with `Money`.
- `Amount` is a large number that rolls when it changes. It only moves text that the server sent. Each digit stands in a slot as wide as a zero, and the size on a stage comes from the widths in `WIDE`, so the number never reaches past the stage. Measure again when the font or the slot changes.
- Put a date in `unbroken` from `lib/day.ts`, so that a line never breaks inside it.

## Layout rules

- The phone and the desktop are two uses. On a phone he ticks with a thumb. On a desktop he adds and edits many bills side by side. `wide` from `lib/wide.ts` picks one with `v-if`. Never draw both and hide one with CSS: a screen reader would meet everything twice.
- Every page is as wide as the menu: `main` in `AppLayout` sets the width. Do not give a page a `max-w-*` of its own.
- On a desktop the list is on the left, and what he opened, or what the page is about, is at the right of it (`Split`).
- The ring and the button of a pool stand at the right end, in the same place on every row and every screen. A row never puts something else there.
- Nothing moves when its content changes. A part of a stage, a hint under a field and the two answers of "Put money in" keep their height when they have nothing to say.
- A list has to read the same with two rows and with forty, with a name of sixty letters, and at 320 px. It is a list of rows, not a row of pictures.
- Every target is at least 44 px. A ring has a name: "Mark Internet paid". The name of a button starts with the words that are on it.

## Changes

- Send a change with `act(change, still)` from a page. `still` is what stays true when it fails: "Internet is still left to pay". In a window or a form use `useSave`, which keeps what he typed, shows the reason next to its field and puts the focus there. Do not call `fetch` for a change to what the screens show.
- A press on a row goes through `press` in `lib/settle.ts` (see `pay` in `lib/bills.ts`). The ring fills at once, the row stays for half a second, and then the list closes up. Until it stands still a second press does nothing. A list that takes part reads its props through `useSettled`, and its rows have `data-move`.
- In the handler, return `state.After(r, err, toast)`. It goes back to the screen, which shows the new numbers. The toast is a `view.Toast`: the words, and the change that undoes it.
- Amounts and dates arrive as finished text. The only sums in the browser are in `lib/cents.ts`: what a window says will follow while he types. They are whole cents, never a float, and the server decides. Never use `parseFloat` or `Number` on an amount.
- Open a window with `show` from `lib/dialogs.ts`. There is one at a time. The field that he came for has `data-first`. On a phone no field gets the focus by itself. When he taps one, `lib/keyboard.ts` puts the drawer at the top of the screen, clear of the keyboard, until it closes. Test a window with a real keyboard on the screen: a browser at phone size has none.
- A form keeps its draft on the device with `useDraft`. Saving, discarding and logging out remove it.

## Motion

- Animate `transform` and `opacity` only, with `--ease-out`. `app.css` stops every animation for people who ask for reduced motion, so do not add a second check. `lib/settle.ts` moves rows from script, so it checks by itself.
- Every link to a page has `view-transition`. The stages share the name `stage`, so one becomes the next. A name may be on a page once.

## Security and offline

- The security header is `default-src 'self'`. An inline script, a `style` attribute in HTML, a `data:` image or a file from another host is blocked. `:style` in Vue works, because it goes through script.
- `public/sw.js` keeps every page that `/api/offline` lists. Add a new page to `handlers/offline` when it should open without the server. Forms are not kept.
- Offline is for looking only. Every press takes `useOff()`: a ring is dashed, and the button is off. Do not queue a change for later.
- A guest never gets the numbers. When the server shows the login, the worker and `lib/fresh.ts` remove the kept pages. A new build removes the pages of the old one. Keep both when you change the worker.

## Verification Commands

```sh
npm run types:check   # vue-tsc
npm run check         # lint and format (npm run check:fix to fix)
npm run build         # production build
```

`check` does not cover `public/` or `components/ui/`. Open the changed page at 390 px and 1440 px, light and dark, and at 320 px with a long name.
