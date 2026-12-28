// Transactions, fetched a page at a time. Pages already seen are kept until the
// data changes, so going back to a list shows it at once.
import { useEffect, useRef, useState } from 'preact/hooks';
import { request, say, store } from './store.js';

let lists = new Map();
let madeFrom = null;
function known() {
  if (madeFrom !== store.data) [lists, madeFrom] = [new Map(), store.data];
  return lists;
}
const fetchPage = (query, after = '') => request('GET', `/api/transactions?${query}&after=${encodeURIComponent(after)}`);

export function usePages(filter) {
  const query = String(new URLSearchParams(filter));
  const [shown, show] = useState({});
  // While a change is being fetched, the list from before it stays on the screen.
  const list = known().get(query) ?? (shown.query === query ? shown.list : null);
  const keep = (value) => {
    if (!value.error) known().set(query, value);
    show({ query, list: value });
  };

  useEffect(() => {
    if (known().has(query)) return;
    let wanted = true;
    fetchPage(query).then((v) => wanted && keep(v), (e) => wanted && keep({ error: e.message }));
    return () => { wanted = false; };
  }, [query, store.data]);

  const busy = useRef(false);
  const more = async () => {
    if (busy.current) return;
    busy.current = true;
    try {
      const page = await fetchPage(query, list.next);
      // A second tap, or a change to the data, already replaced this list.
      if (known().get(query) === list) keep({ ...list, rows: [...list.rows, ...page.rows], next: page.next });
    } catch (e) {
      say(e.message);
    } finally {
      busy.current = false;
    }
  };
  return { list, more };
}
