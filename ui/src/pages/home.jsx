import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import { flushSync } from 'preact/compat';
import { BlockTitle, List, ListItem, Preloader, Progressbar, f7 } from 'framework7-react';
import { Logo } from '../logo.jsx';
import { isAt, pathOf, pickFirst } from '../lib/nav.js';
import { usePages } from '../lib/pages.js';
import { card, cardLine, load, plural, set, store, useStore } from '../lib/store.js';
import { waiting } from '../lib/upload.js';
import { iconOf } from '../icons.js';
import { Amount, Detail, Row, Rows, Short, Top } from '../parts.jsx';
import { EditLink, changeCategory } from './edit.jsx';

const monthOf = (ref) => store.data.months.find((m) => m.ref === ref);
const open = () => store.data.months.find((m) => m.ref === store.data.open) ?? store.data.months[0];

export function Offline() {
  if (!store.offline) return null;
  const when = new Intl.DateTimeFormat('en-GB', { timeZone: 'Asia/Kuala_Lumpur', day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
  return <Rows className="offline"><Row icon="warn" title="Offline" small={`Saved ${when.format(store.seen)}`} value="Try again" onClick={() => load()} /></Rows>;
}

export function NeedsYou() {
  const n = store.data.questions.length + waiting().length;
  return n ? <Rows><Row chevron icon="ask" look title={`${plural(n, 'question')} for you`} small="Your answers change the totals" onClick={() => set({ modal: { name: 'add' } })} /></Rows> : null;
}

export function Home() {
  useStore();
  const { months, years, last12 } = store.data;
  const first = open();
  const [unfolded, setUnfolded] = useState(first?.ref);
  const press = (ref) => (li) => unfold(li, () => setUnfolded(unfolded === ref ? null : ref));
  const average = last12?.average ? `Avg ${last12.average}/month` : null;
  return (
    <Top title={store.wide ? 'Home' : <Logo />} ptr={!store.wide} onPtrRefresh={(done) => load().then(done)} onPageAfterIn={() => pickFirst(first && pathOf(first.ref))}>
      <Offline />
      <NeedsYou />
      {months.length ? null : <div class="empty"><h2>Add your first statement</h2><p>Choose the PDFs from your bank. Dooit adds up what you spent each month.</p></div>}
      {years.length > 1 ? <Rows><ListItem title={`Last ${plural(last12.months, 'month')}`} footer={average} after={last12.total} /></Rows> : null}
      {years.map((y) => {
        const list = months.filter((m) => m.year === y.year);
        return (
          <section key={y.year}>
            <BlockTitle className="year"><b>{y.year}</b>{years.length === 1 && average ? <small>{average}</small> : null}<span>{y.total}</span></BlockTitle>
            <List strong inset className="months">
              <ul>{list.map((m) => (store.wide ? <Pick key={m.ref} month={m} /> : <Unfold key={m.ref} month={m} open={m.ref === unfolded} onPress={press(m.ref)} />))}</ul>
            </List>
            {list.some((m) => m.status !== 'full') ? <p class="legend"><Progressbar progress={100} className="hollow" />Not complete</p> : null}
          </section>
        );
      })}
    </Top>
  );
}

// The months are one chart: a short row for each, so a year fits on the screen. A solid
// bar is a complete month, a hollow one is not.
const Bar = ({ month: m }) => <Progressbar progress={m.share || 0.1} className={m.status === 'full' ? '' : 'hollow'} />;
const name = (m) => <><span aria-hidden="true">{m.short.slice(0, 3)}</span><span class="sr">{m.name}{m.status === 'full' ? '' : `, ${m.label}`}</span></>;

const Pick = ({ month: m }) => (
  <ListItem link={pathOf(m.ref)} reloadDetail selected={isAt(pathOf(m.ref)) || store.path.startsWith(pathOf(m.ref))} noChevron title={name(m)} after={m.total}><span slot="after-title" class="track"><Bar month={m} /></span></ListItem>
);

// On a phone a month opens in its place, one at a time.
function Unfold({ month: m, open: isOpen, onPress }) {
  const row = useRef();
  useLayoutEffect(() => {
    const link = row.current.closest('.item-link');
    link.setAttribute('role', 'button');
    link.setAttribute('aria-expanded', isOpen);
  }, [isOpen]);
  return (
    <ListItem link="#" className={isOpen ? 'fold open' : 'fold'} title={isOpen ? m.name : name(m)} after={isOpen ? null : m.total} onClick={() => onPress(row.current.closest('li'))}>
      <span slot="after-title" class="track" ref={row}>{isOpen ? null : <Bar month={m} />}</span>
      {isOpen ? <Month slot="root-end" month={m} /> : null}
    </ListItem>
  );
}

// Opens or closes a month. The new page is there at once, with the opened month at the top
// of the screen, and then everything slides from where it was. Two heights that change
// together would pull the page away under the finger.
function unfold(li, change) {
  const page = li.closest('.page-content');
  const parts = [...page.querySelectorAll('.fold, .year, .legend')];
  const top = (e) => e.getBoundingClientRect().top;
  const was = parts.map(top);
  const from = top(li);
  const scrolled = page.scrollTop;
  flushSync(change);

  const opened = li.classList.contains('open');
  const start = top(li) - top(page) + page.scrollTop; // from the top of the page
  const header = page.closest('.page').querySelector('.navbar').offsetHeight;
  if (!opened) page.scrollTop += top(li) - from;
  // The first months fit under the year. For the others the page moves up.
  else page.scrollTop = start < page.clientHeight * 0.42 ? 0 : start - header - 8;
  // Only a finger that scrolls hides the tab bar, this does not.
  if (page.scrollTop !== scrolled) addEventListener('scroll', (e) => e.stopImmediatePropagation(), { capture: true, once: true });

  if (matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  const how = { duration: 300, easing: 'cubic-bezier(.32, .72, 0, 1)' };
  parts.forEach((e, i) => {
    const by = was[i] - top(e);
    if (by) e.animate([{ transform: `translateY(${by}px)` }, { transform: 'none' }], how);
  });
  li.querySelector('.month')?.animate([{ clipPath: 'inset(0 0 100% 0)' }, { clipPath: 'inset(0)' }], how);
}

// What a month is made of.
function Month({ month: m }) {
  const c = m.compare;
  const to = (...parts) => ({ to: pathOf(m.ref, ...parts), deep: true });
  return (
    <div class="month">
      <div class="total"><Amount>{m.total}</Amount><p>{m.status === 'full' ? `${m.span} · Complete` : m.span}</p></div>
      <Rows className="summary">
        {m.status === 'full' ? null : <Row {...to('statements')} icon={m.status === 'missing' ? 'warn' : 'file'} look={m.status === 'missing'} title={m.title} small={m.note} />}
        {c ? <Row {...to('compare')} icon="compare" title={c.diff === 'Same' ? `Same as ${c.with}` : c.diff} small={c.diff === 'Same' ? null : `than ${c.with}${c.whole ? '' : ', same days'}`} /> : null}
        <Row {...to('all')} icon="list" title="All transactions" />
      </Rows>
      <div class="columns">
        <div>
          <BlockTitle>By card</BlockTitle>
          <Rows>{m.cards.map((x) => <Row key={x.id} {...to('card', x.id)} title={card(x.id).name} tag={x.missing ? 'Missing' : x.differs ? 'Check' : null} small={cardLine(card(x.id))} value={x.amount || '–'} />)}</Rows>
        </div>
        <div>
          <BlockTitle>By category</BlockTitle>
          <Short first={store.wide ? Infinity : 6} rows={m.categories.map((x) => <Row key={x.name} {...to('category', x.name)} icon={iconOf(x.name)} title={x.name} value={x.amount} share={x.share} />)} />
        </div>
      </div>
    </div>
  );
}

const Gone = () => <Detail title="Not here"><div class="empty"><p>There is no such month.</p></div></Detail>;

export function MonthPage({ f7route }) {
  useStore();
  const m = monthOf(f7route.params.month);
  return m ? <Detail title={m.name}><Month month={m} /></Detail> : <Gone />;
}

export function Statements({ f7route }) {
  useStore();
  const m = monthOf(f7route.params.month);
  if (!m) return <Gone />;
  return (
    <Detail deep title="Statements" small={m.name}>
      <Rows>
        {m.statements.map((s) => <Row key={s.card} title={card(s.card).name} tag={s.missing ? 'Missing' : null} small={`${cardLine(card(s.card))}. ${s.text}`} />)}
        {m.payment ? <Row chevron icon="ask" look title="A card that is not here" small={m.payment.text} onClick={() => set({ modal: { name: 'add' } })} /> : null}
      </Rows>
    </Detail>
  );
}

export function Compare({ f7route }) {
  useStore();
  const m = monthOf(f7route.params.month);
  const c = m?.compare;
  if (!c) return <Gone />;
  return (
    <Detail deep title="Compared" small={m.name}>
      <Rows><Row title={m.name} value={c.now} /><Row title={c.with} value={c.was} /></Rows>
      <BlockTitle>By card</BlockTitle>
      <Rows>{c.cards.map((r) => <Row key={r.id} title={card(r.id).name} small={`${cardLine(card(r.id))}. ${r.text}`} value={r.diff || 'Left out'} />)}</Rows>
    </Detail>
  );
}

export function Transactions({ f7route }) {
  useStore();
  const { month, card: id = '', category = '' } = f7route.params;
  const m = monthOf(month);
  const [out, showOut] = useState(false);
  const query = { month, card: id, category };
  const { list, more } = usePages(query);
  if (!m) return <Gone />;
  const c = id && card(+id);
  return (
    <Detail deep title={c ? c.name : category || 'All transactions'} small={c ? `${cardLine(c)}, ${m.name}` : m.name} action={c ? <EditLink id={c.id} /> : null} infinite infinitePreloader={false} onInfinite={() => list?.next && more()}>
      {!list ? <div class="empty"><Preloader /></div> : list.error ? <div class="empty"><p>{list.error}</p></div> : (
        <>
          <div class="total"><Amount>{list.total}</Amount></div>
          {list.rows.length ? <Lines list={list} more={more} query={query} /> : <div class="empty"><p>Nothing here.</p></div>}
          {list.out ? <><BlockTitle>Not counted</BlockTitle>{out ? <NotCounted query={query} /> : <Rows><Row className="more" title={`Show ${list.out}`} onClick={() => showOut(true)} /></Rows>}</> : null}
        </>
      )}
    </Detail>
  );
}

function NotCounted({ query }) {
  const { list, more } = usePages({ ...query, out: '1' });
  if (!list) return <div class="empty"><Preloader /></div>;
  return list.error ? <div class="empty"><p>{list.error}</p></div> : <Lines list={list} more={more} query={query} />;
}

const Lines = ({ list, more, query }) => (
  <Rows>
    {list.rows.map((t, i) => <Row key={i} className="line" icon={query.category ? null : t.group ? iconOf(t.group) : 'compare'} title={t.title} small={[t.day, query.category && t.text !== 'Refund' ? '' : t.text, query.card ? '' : card(t.card)?.name].filter(Boolean).join(' · ')} value={t.amount} onClick={t.group ? () => changeCategory(t) : undefined} />)}
    {list.next ? <Row className="more" title="Show more" onClick={more} /> : null}
  </Rows>
);
