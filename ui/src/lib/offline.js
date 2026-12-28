// The last answers of the server, kept on this device so that Dooit opens without it.
// Browsers allow this on https and localhost only. The name of the copy has the build
// in it, because another version of the app may expect other fields.
const PREFIX = 'kept ';
const NAME = PREFIX + import.meta.url.split('/').pop();
export const STATE = '/api/state';

export const canKeep = isSecureContext && 'caches' in window;
export const isKeeping = () => canKeep && localStorage.getItem('offline') !== 'off';

const forget = async (all) => { for (const name of await caches.keys()) if (name.startsWith(PREFIX) && (all || name !== NAME)) await caches.delete(name); };
let last = canKeep ? forget(false).catch(() => {}) : null;
const queue = (work) => { last = last.then(work).catch(() => {}); return last; }; // one at a time, and never a reason to fail

export function keep(path, data) {
  if (!isKeeping()) return;
  queue(async () => {
    if (!isKeeping()) return;
    const box = await caches.open(NAME);
    const text = JSON.stringify(data);
    if (path === STATE && await (await box.match(STATE))?.text() !== text) {
      for (const r of await box.keys()) await box.delete(r); // lists made from the numbers before
    }
    await box.put(path, new Response(text, { headers: { 'x-at': Date.now() } }));
  });
}

export async function kept(path) {
  if (!isKeeping()) return null;
  try {
    const res = await (await caches.open(NAME)).match(path);
    return res ? { data: await res.json(), at: +res.headers.get('x-at') } : null;
  } catch {
    return null;
  }
}

export function setKeeping(on) {
  if (on) localStorage.removeItem('offline');
  else localStorage.setItem('offline', 'off');
  return on ? null : queue(() => forget(true));
}

// PDFs that another app shared to Dooit. See sw.js. Only the page that the share opened
// takes them: a page that is being replaced would take them with it.
let shared = location.search === '?shared';
if (shared) history.replaceState(history.state, '', location.pathname);
export async function takeShared() {
  if (!shared || !canKeep || !await caches.has('inbox')) return [];
  shared = false;
  const box = await caches.open('inbox');
  const found = await Promise.all((await box.keys()).map(async (r) => {
    const res = await box.match(r);
    return new File([await res.blob()], decodeURIComponent(res.headers.get('x-name')), { type: 'application/pdf' });
  }));
  await caches.delete('inbox');
  return found;
}
