// Pages have real addresses: /, /2026-06, /2026-06/card/3, /cards, /cards/3, /settings,
// /settings/passwords. Framework7 opens them. On a desktop a detail opens beside its list.
import { f7 } from 'framework7-react';
import { redraw, store } from './store.js';

export const WIDE = 960;
export const pathOf = (...parts) => `/${parts.map((p) => encodeURIComponent(p)).join('/')}/`;
export const isAt = (to) => store.path.replace(/\/?$/, '/') === to;
export const section = () => { const first = store.path.split('/')[1]; return first === 'cards' || first === 'settings' ? first : 'home'; };

// An address that is opened directly gets the pages above it, so that Back goes there and
// not out of the app. Framework7 reads its own list from the storage.
export function prepare() {
  const path = location.pathname.replace(/\/?$/, '/');
  const parts = path.split('/').filter(Boolean);
  const top = section() === 'home' ? '/' : `/${parts[0]}/`;
  const month = store.wide && top === '/' && parts.length > 1 ? [`/${parts[0]}/`] : [];
  const pages = [...new Set([top, ...month, path])];
  localStorage.setItem('f7router-view_main-history', JSON.stringify(pages));
  if (history.state?.view_main) return;
  // On a desktop the list is always there, so it is no step of its own.
  const [first, ...rest] = store.wide && pages.length > 1 ? pages.slice(1) : pages;
  history.replaceState({ view_main: { url: first } }, '', first);
  for (const url of rest) history.pushState({ view_main: { url } }, '', url);
}

const router = () => f7.views.main.router;
export const go = (to, options) => router().navigate(to, options);
// Another part of the app. It starts at its first page again.
export const goTo = (to) => { if (section() !== (to.split('/')[1] || 'home') || !isAt(to)) go(to, { reloadAll: true, animate: false }); };

// The page before this one stays underneath. Nothing in it may take the focus. On a desktop
// the list is beside it, and stays in use.
export const shield = () => document.querySelectorAll('.view > .page').forEach((e) => { e.inert = e.classList.contains('page-previous') && !(store.wide && e.classList.contains('page-master')); });

export function watch() {
  const from = []; // the rows that opened the pages on the screen
  // Framework7 hides the page that is left while the focus is still in it. The focus has to
  // go first, or a screen reader stays in a page that is not there any more.
  const r = router();
  const place = r.setPagePosition.bind(r);
  r.setPagePosition = (el, position, hidden) => {
    const at = document.activeElement;
    if (hidden === true && at !== document.body && el[0]?.contains(at)) at.blur();
    place(el, position, hidden);
  };
  document.addEventListener('page:position', () => setTimeout(shield));
  f7.on('routeChange', (to) => {
    store.path = to.path;
    redraw();
  });
  f7.on('pageBeforeIn', ({ direction }) => { if (direction === 'forward') from.push(document.activeElement); });
  f7.on('pageAfterIn', ({ el, direction }) => {
    shield();
    const at = document.activeElement;
    const row = direction === 'backward' ? from.pop() : null;
    if (at !== document.body && at.isConnected && !at.closest('[inert]') && (store.wide || !row)) return;
    (row?.isConnected && !row.closest('[inert]') ? row : direction && el.querySelector('.navbar .title'))?.focus({ preventScroll: true });
  });
}

// Something is always picked on a desktop. Without a choice it is the first in the list.
export function pickFirst(to) {
  if (!to || !store.wide) return;
  setTimeout(() => { // the router is still busy with the list itself
    if (router().currentRoute.route?.master) go(to, { reloadDetail: true, animate: false });
  });
}
