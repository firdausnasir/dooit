// Files go to the server one at a time, so progress is real. A locked file stays
// here, in the browser, until its password is typed.
import { hush } from './say.js';
import { plural, redraw, request, say, set, store } from './store.js';

const LIMIT = 20 * 1024 * 1024;
let next = 1;
let running = false;

export const needsAnswer = (f) => f.status === 'locked' || f.status === 'unused';
export const waiting = () => store.files.filter(needsAnswer);
export const reading = () => store.files.some((f) => f.status === 'queued' || f.status === 'reading');

export function addFiles(list) {
  const files = [...list].map((file) => ({ id: next++, file, name: file.name, status: 'queued', text: '', cards: [] }));
  if (!files.length) return;
  hush();
  for (const f of files) if (f.file.size > LIMIT) Object.assign(f, { status: 'failed', text: 'Larger than 20 MB', file: null });
  // Files that still need an answer stay in the list with the new ones.
  set({ files: [...(reading() ? store.files : waiting()), ...files], modal: { name: 'add' } });
  run();
}

async function run() {
  if (running) return;
  running = true;
  for (let f; (f = store.files.find((x) => x.status === 'queued'));) await send(f);
  running = false;
  if (store.modal) return; // it shows the result itself
  const text = summary();
  store.files = waiting();
  say(text);
}

export const isAdded = (f) => ['saved', 'replaced', 'same'].includes(f.status);
export const summary = () => `${store.files.filter(isAdded).length} of ${plural(store.files.length, 'file')} added`;

async function send(f, extra) {
  // A file that gets its password keeps its form on the screen meanwhile.
  if (!extra) f.status = 'reading';
  redraw();
  const form = new FormData();
  form.append('file', f.file, f.name);
  for (const [k, v] of Object.entries(extra ?? {})) form.append(k, v);
  try {
    const { state, ...result } = await request('POST', '/api/upload', form);
    Object.assign(f, result);
    store.data = state;
  } catch (e) {
    Object.assign(f, { status: 'failed', text: e.message });
  }
  if (!needsAnswer(f)) f.file = null;
  redraw();
}

export async function unlock(f, password, remember) {
  await send(f, { password, remember: remember ? '1' : '' });
  if (f.status === 'locked') return false;
  // Statements from one bank share a password, so try it on the others.
  for (const other of store.files.filter((x) => x.status === 'locked')) {
    await send(other, { password });
    if (other.status === 'locked') other.text = 'It needs a password';
  }
  redraw();
  return true;
}
export const confirmUnused = (f) => send(f, { unused: '1' });
export function skip(f) {
  Object.assign(f, { status: 'failed', text: 'Skipped', file: null });
  redraw();
}
