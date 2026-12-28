---
name: inertia-frontend
description: Builds the Inertia v3, Vue, TypeScript and Tailwind interface of this Laravel for Go application. Use when creating or editing files under resources/js/, resources/css/, resources/views/ or public/, or when wiring Inertia responses and shared props.
---

# Inertia Frontend (Vue + TypeScript + Vite Plus)

Read `<docs>/inertia.md` (find `<docs>` with `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) for the server side: rendering, optional and scroll props, flash data, error pages and testing. For the browser side (`@inertiajs/vue3`, `router`, `<Link>`, `<InfiniteScroll>`), use https://inertiajs.com/docs/v3. Its server examples are in Laravel PHP, so always check the installed `<docs>/inertia.md` for the Go API.

## Layout

- `resources/js/app.ts`: the entry point.
- `resources/js/pages/`: `inertia.Render("Cards/Show", ...)` shows `pages/Cards/Show.vue`. `pages/Error.vue` is the error page.
- `resources/js/layouts/AppLayout.vue`: the menu, the file input, the dialogs and the messages. It stays while pages change.
- `resources/js/components/`: the app's own parts. `Row` and `Rows` make every list, and `Modal` is a drawer on a phone and a window on a desktop.
- `resources/js/components/ui/`: shadcn-vue parts. Add one with `npx shadcn-vue@latest add <name>` before writing your own.
- `resources/js/types.ts`: what the server sends. It has to match `ledger/report.go`.
- `resources/js/lib/`: `act.ts` sends changes, `dialogs.ts` opens dialogs, `files.ts` uploads, `fresh.ts` and `offline.ts` keep the app up to date.
- `resources/views/app.html`: the document around every page.

## Rules

- Pass only the props that the page needs. Amounts and dates are finished text: the browser does no arithmetic on money.
- Send a change with `act(change, undo?)`, or with `send(change)` when the caller shows the problem itself. Do not call `fetch` for a change to what the screens show.
- In the handler, return `state.After(r, err, "Message")`. It goes back to the screen, which shows the new numbers.
- Open dialogs with `show`, `choose` or `confirm` from `lib/dialogs.ts`. There is one at a time.
- Use `<Link>` for pages, and a plain `<a download>` for files.
- The colours are tokens in `resources/css/app.css`. Do not create a `tailwind.config.js`, and do not write colours into components.
- The security header is `default-src 'self'`. An inline script, a `style` attribute in HTML, a `data:` image or a file from another host is blocked. `:style` in Vue works, because it goes through script.
- `public/sw.js` keeps every page that `/api/offline` lists. Add a new page to `handlers/offline` when it should open without the server.

## Verification Commands

```sh
npm run types:check   # vue-tsc
npm run check         # lint and format (npm run check:fix to fix)
npm run build         # production build
```
