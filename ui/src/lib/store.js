// One copy of what the server said, drawn again after every change. The server
// answers each change with the whole new state, so no screen can be out of date.
import { useLayoutEffect, useState } from 'preact/hooks';
import { STATE, keep, kept, takeShared } from './offline.js';
import { say } from './say.js';
import { addFiles } from './upload.js';

export const store = {
  data: null,
  failed: false,
  offline: false, // the server is away, and data is what it said last
  seen: 0, // when it said that
  path: location.pathname, // the page on the screen, see nav.js
  wide: false, // a desktop: the list and its detail are side by side
  modal: null, // { name, ...props }
  files: [], // chosen files, see upload.js
};

const screens = new Set();
export const redraw = () => screens.forEach((draw) => draw());
export const set = (changes) => { Object.assign(store, changes); redraw(); };
// Framework7 keeps several pages alive, so each one asks to be drawn again.
export function useStore() {
  const [, count] = useState(0);
  useLayoutEffect(() => {
    const draw = () => count((n) => n + 1);
    screens.add(draw);
    return () => screens.delete(draw);
  }, []);
  return store;
}

const AWAY = 'Dooit is not answering. Check that it is running';
let changes = 0;

function answered(yes) {
  if (yes) store.seen = Date.now();
  const offline = !yes && !!store.data;
  if (store.offline !== offline) set({ offline });
}

// ask goes to the server and nowhere else. wait is how long it may take, in milliseconds.
async function ask(method, path, body, wait) {
  const form = body instanceof FormData;
  let res, data;
  try {
    res = await fetch(path, { method, body: form ? body : body && JSON.stringify(body), headers: body && !form ? { 'Content-Type': 'application/json' } : {}, signal: wait ? AbortSignal.timeout(wait) : undefined });
    if (res.status >= 502 && res.status <= 504) throw new Error(); // the server behind https is away
    data = res.ok ? await res.json() : await res.json().catch(() => ({}));
  } catch {
    answered(false);
    throw Object.assign(new Error(AWAY), { away: true });
  }
  if (!res.ok) throw new Error(data.error ?? 'Something went wrong');
  const state = data.state ?? data;
  if (method !== 'GET') changes++;
  if (state.months) keep(STATE, state);
  else if (method === 'GET') keep(path, data);
  answered(true);
  return data;
}

// request answers from this device when the server is away.
export async function request(method, path, body) {
  const old = method === 'GET' ? await kept(path) : null;
  try {
    return await ask(method, path, body, old ? 5000 : 0);
  } catch (e) {
    if (old && e.away) return old.data;
    if (method === 'GET' && store.offline) throw new Error('Not saved on this device yet');
    throw e;
  }
}

// load shows what is on this device at once, and the newest numbers when they come.
let loading = false;
export async function load() {
  if (loading) return;
  loading = true;
  const before = changes;
  const old = await kept(STATE);
  if (!store.data && old) set({ data: old.data, seen: old.at });
  try {
    const data = await ask('GET', STATE, undefined, old ? 5000 : 0);
    // A change made meanwhile has already brought newer numbers.
    const same = before !== changes || JSON.stringify(data) === JSON.stringify(store.data);
    set({ data: same ? store.data : data, failed: false });
    const shared = await takeShared();
    if (shared.length) addFiles(shared);
  } catch {
    if (!store.data) set({ failed: true });
  } finally {
    loading = false;
  }
}

// For what cannot work without the server. It says so, instead of failing later.
export const isOffline = () => { if (store.offline) say('Offline. Try again when Dooit answers'); return store.offline; };

// act sends a change. back is the change that undoes it.
export async function act([method, path, body], text, back) {
  try {
    set({ data: await request(method, path, body) });
    if (text) say(typeof text === 'function' ? text(store.data) : text, back && (() => act(back, 'Undone')));
    return true;
  } catch (e) {
    say(e.message);
    return false;
  }
}

export { say };

export const card = (id) => store.data.cards.find((c) => c.id === id);
// Which card it is: "UOB card 1111", or "Card 1111" when its name already says the bank.
export function cardLine(c) {
  const kind = c.kind === 'Bank account' ? 'account' : 'card';
  const line = `${c.name.toLowerCase().includes(c.bank.toLowerCase()) ? '' : `${c.bank} `}${kind} ${c.last4 || 'without a number'}`;
  return line[0].toUpperCase() + line.slice(1);
}
export const monthNow = (data = store.data) => data.months.find((m) => m.ref === data.open);
export const newTotal = (data) => { const m = monthNow(data); return m ? `${m.name} is ${m.total}` : 'Saved'; };
export const plural = (n, word) => `${n} ${word}${n === 1 ? '' : 's'}`;
