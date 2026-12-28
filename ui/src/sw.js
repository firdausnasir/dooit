// Runs beside the app, so that it opens without the server, and takes PDFs that are
// shared to it on Android. It keeps the app's own files only. What you spent is kept
// by lib/offline.js, and only if that is on in Settings.
const { files, version } = BUILD; // filled in by build.mjs
const SHELL = `shell ${version}`;
const INBOX = 'inbox'; // emptied by lib/offline.js
const WAIT = 3000;

addEventListener('install', (e) => {
  skipWaiting();
  e.waitUntil(caches.open(SHELL).then((box) => box.addAll(files.map((f) => new Request(f, { cache: 'reload' })))));
});

addEventListener('activate', (e) => {
  e.waitUntil(caches.keys()
    .then((names) => Promise.all(names.filter((n) => n.startsWith('shell ') && n !== SHELL).map((n) => caches.delete(n))))
    .then(() => clients.claim()));
});

addEventListener('fetch', (e) => {
  const { request } = e;
  const { origin, pathname } = new URL(request.url);
  if (origin !== location.origin) return;
  if (request.method === 'POST' && pathname === '/share') return e.respondWith(receive(request));
  if (request.method !== 'GET' || pathname.startsWith('/api/') || pathname === '/healthz') return;
  if (pathname.startsWith('/assets/')) return e.respondWith(kept(pathname).then((r) => r ?? fetch(request))); // the name changes with the content
  const page = request.mode === 'navigate';
  if (page || files.includes(pathname)) e.respondWith(newest(request, page ? '/' : pathname));
});

const kept = async (path) => (await caches.open(SHELL)).match(path);

// The server first, so that a new version shows at once. The kept copy when it is
// away, or slow to answer.
async function newest(request, path) {
  const old = await kept(path);
  if (!old) return fetch(request);
  try {
    const late = new Promise((_, no) => { setTimeout(no, WAIT); });
    const res = await Promise.race([fetch(request), late]);
    return res.status >= 502 && res.status <= 504 ? old : res;
  } catch {
    return old;
  }
}

async function receive(request) {
  try {
    const box = await caches.open(INBOX);
    const shared = (await request.formData()).getAll('file').filter((f) => f instanceof File);
    await Promise.all(shared.map((f, i) => box.put(`/${Date.now()}-${i}`, new Response(f, { headers: { 'x-name': encodeURIComponent(f.name) } }))));
  } catch { /* the app opens without them */ }
  return Response.redirect('/?shared', 303);
}
