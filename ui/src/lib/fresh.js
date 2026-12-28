// An installed app stays open for days, so it looks for new numbers and for a new
// version of itself whenever it comes back to the screen.
import { load, store } from './store.js';

const OLD = 60 * 1000;
const worker = navigator.serviceWorker; // https and localhost only
let changed = false;

const renew = () => { if (changed && !store.modal) location.reload(); };

if (worker) {
  let had = !!worker.controller; // the first worker is not a new version
  worker.addEventListener('controllerchange', () => { changed ||= had; had = true; renew(); });
  worker.register('/sw.js').catch(() => {});
}
document.addEventListener('visibilitychange', () => {
  if (document.hidden) return;
  renew();
  worker?.getRegistration().then((r) => r?.update()).catch(() => {});
  if (store.offline || Date.now() - store.seen > OLD) load();
});
addEventListener('online', load);
setInterval(() => { if (store.offline && !document.hidden) load(); }, 20 * 1000);
