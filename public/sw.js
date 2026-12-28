// Runs beside the app, so that it opens without the server, and takes PDFs that are shared
// to it on Android. Its address has the version of the build in it (see lib/fresh.ts), so
// every build gets its own worker and its own copies.
const VERSION = new URL(location).searchParams.get('v') ?? '';
const SHELL = `shell ${VERSION}`; // the app's own files
const PAGES = `pages ${VERSION}`; // what the screens said last
const INBOX = 'inbox'; // emptied by lib/offline.ts
const OFF = 'keep nothing'; // there when the owner turned Offline copy off
const OWN = ['/theme.js', '/app.webmanifest', '/icon.svg', '/icon-180.png', '/icon-192.png', '/icon-512.png'];
const DOOR = ['/login', '/setup']; // what the server shows to someone who is not logged in
const WAIT = 3000;

const DATA = /(<script data-page="app" type="application\/json">)([^]*?)(<\/script>)/;
const FRAME = '/ frame'; // the document around a page. No address has a space in it
const STAMP = '/ stamp';

addEventListener('install', (e) => {
    skipWaiting();
    e.waitUntil((async () => {
        const manifest = await (await fetch('/build/manifest.json', { cache: 'no-cache' })).json();
        const built = Object.values(manifest).flatMap((f) => [f.file, ...(f.css ?? []), ...(f.assets ?? [])]);
        const box = await caches.open(SHELL);
        await box.addAll([...new Set(built)].map((f) => `/build/${f}`));
        await box.addAll(OWN.map((f) => new Request(f, { cache: 'reload' })));
    })());
});

addEventListener('activate', (e) => {
    e.waitUntil((async () => {
        for (const name of await caches.keys()) if (![SHELL, PAGES, INBOX, OFF].includes(name)) await caches.delete(name);
        await clients.claim();
    })());
});

addEventListener('fetch', (e) => {
    const { request } = e;
    const { origin, pathname } = new URL(request.url);
    if (origin !== location.origin) return;
    if (request.method === 'POST' && pathname === '/share') return e.respondWith(receive(request));
    if (request.method !== 'GET' || pathname.startsWith('/api/') || pathname === '/healthz') return;
    if (pathname.startsWith('/build/assets/')) return e.respondWith(caches.match(pathname).then((r) => r ?? fetch(request))); // the name changes with the content
    if (OWN.includes(pathname)) return e.respondWith(newest(request, () => caches.match(pathname)).then((r) => r ?? Response.error()));
    const part = request.headers.has('X-Inertia-Partial-Component');
    if (request.mode === 'navigate') e.respondWith(page(e, pathname, true));
    else if (request.headers.has('X-Inertia') && !part) e.respondWith(page(e, pathname, false));
});

// The server first, so that new numbers show at once. The copy when it is away, or slow.
// Nothing when there is no copy either.
// An answer that comes after the copy was shown goes to late, when there is one.
async function newest(request, copy, late) {
    const old = await copy();
    const asked = fetch(request);
    const slow = new Promise((_, no) => { if (old) setTimeout(no, WAIT); });
    try {
        const res = await Promise.race([asked, slow]);
        if (res.status < 502 || res.status > 504) return res; // the server behind https is away
        return old;
    } catch {
        late?.(asked);
        return old;
    }
}

// The server shows its login instead of the page. A page that the browser opens itself
// only says that it was sent on, and nothing sends the owner on.
const closed = (res) => res.type === 'opaqueredirect' || (!!res.url && DOOR.includes(new URL(res.url).pathname));

async function page(e, path, whole) {
    const copy = async () => {
        if (await caches.has(OFF)) return;
        const box = await caches.open(PAGES);
        const [data, frame] = [await box.match(path), whole && await box.match(FRAME)];
        if (!data || (whole && !frame)) return;
        const text = await data.text();
        if (!whole) return new Response(text, { headers: { 'Content-Type': 'application/json', 'X-Inertia': 'true', Vary: 'X-Inertia' } });
        const html = (await frame.text()).replace(DATA, (_, start, old, end) => start + text.replaceAll('<', '\\u003c') + end);
        return new Response(html, { headers: frame.headers });
    };
    // A slow server gets the copy shown. Its answer still counts when it says that the
    // login ended, or the copy would stay on a device that was logged out somewhere else.
    const late = (asked) => e.waitUntil(asked.then((res) => closed(res) && forget()).catch(() => {}));
    const res = await newest(e.request, copy, late);
    if (!res) return whole ? new Response(AWAY, { status: 503, headers: { 'Content-Type': 'text/html; charset=utf-8' } }) : missing(path);
    // An answer that was sent on to the login has the login's address, and is never the
    // copy of the page that was asked for.
    if (res.ok && res.url && DOOR.includes(new URL(res.url).pathname)) e.waitUntil(forget().catch(() => {}));
    else if (res.ok && res.url && !res.redirected) e.waitUntil(keep(path, res.clone(), whole).catch(() => {}));
    return res;
}

// The server said that nobody is logged in. A guest must not read what the owner kept.
async function forget() {
    for (const name of await caches.keys()) if (name.startsWith('pages ')) await caches.delete(name);
}

// A link to a page that is not kept opens the app's own error page. Like every kept page
// it asks again until the server answers, and then shows what it should.
const missing = (path) => new Response(JSON.stringify({
    component: 'Error', url: path, version: VERSION, props: { error: { status: 503 }, errors: {}, questions: [], newTotal: '', offline: Date.now() },
}), { headers: { 'Content-Type': 'application/json', 'X-Inertia': 'true', Vary: 'X-Inertia' } });

const AWAY = `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>Dooit</title>
<style>:root{color-scheme:light dark;font-family:system-ui,sans-serif}body{display:grid;place-content:center;min-height:90vh;padding:24px;text-align:center}a{font-weight:600}</style>
<h1>Dooit is not answering</h1><p>Check that it is running, then try again.</p><p><a href="">Try again</a> or <a href="/">go to Home</a></p></html>`;

async function keep(path, res, whole) {
    if (await caches.has(OFF)) return;
    let text = await res.text();
    const box = await caches.open(PAGES);
    if (whole) {
        const found = text.match(DATA);
        if (!found) return;
        await box.put(FRAME, new Response(text, { headers: { 'Content-Type': 'text/html; charset=utf-8', 'Content-Security-Policy': res.headers.get('Content-Security-Policy') ?? '' } }));
        text = found[2];
    }
    const data = JSON.parse(text);
    if (data.component.startsWith('Auth/')) return; // the login is never worth keeping
    delete data.flash; // a message is shown once
    data.props.errors = {};
    data.props.offline = Date.now(); // the page shows when it was kept
    await box.put(path, new Response(JSON.stringify(data)));
    if (await caches.has(OFF)) await caches.delete(PAGES); // turned off in the meantime
}

// The app sends every page worth keeping, with a stamp that changes when they do.
let work = Promise.resolve();
addEventListener('message', (e) => {
    const { pages, stamp, version } = e.data;
    if (version !== VERSION) return;
    work = work.then(() => fill(pages, stamp)).catch(() => {}); // one at a time, and never a reason to fail
    e.waitUntil(work);
});

async function fill(pages, stamp) {
    if (await caches.has(OFF)) return;
    const box = await caches.open(PAGES);
    const same = await (await box.match(STAMP))?.text() === stamp;
    if (!same) {
        // Lists that were opened before, made from older numbers.
        for (const r of await box.keys()) {
            const path = decodeURI(new URL(r.url).pathname);
            if (path !== FRAME && !pages.includes(path)) await box.delete(r);
        }
    }
    const wanted = [];
    for (const path of pages) if (!same || !await box.match(path)) wanted.push(path);
    const next = async () => {
        for (let path; (path = wanted.shift());) {
            const res = await fetch(path, { headers: { 'X-Inertia': 'true', 'X-Inertia-Version': VERSION, 'X-Requested-With': 'XMLHttpRequest' } });
            // The login ended meanwhile: the server says 401 to this, or sends it on.
            if (res.status === 401 || res.redirected) await forget();
            if (!res.ok || res.redirected) throw new Error(path);
            await keep(path, res, false);
        }
    };
    await Promise.all([next(), next(), next()]);
    await box.put(STAMP, new Response(stamp));
}

async function receive(request) {
    try {
        const box = await caches.open(INBOX);
        const shared = (await request.formData()).getAll('file').filter((f) => f instanceof File);
        await Promise.all(shared.map((f, i) => box.put(`/${Date.now()}-${i}`, new Response(f, { headers: { 'x-name': encodeURIComponent(f.name) } }))));
    } catch { /* the app opens without them */ }
    return Response.redirect('/?shared', 303);
}
