import { useLayoutEffect, useRef, useState } from 'preact/hooks';
import { BlockTitle, ListItem, Toggle } from 'framework7-react';
import { isAt, pathOf, pickFirst } from '../lib/nav.js';
import { act, card, cardLine, newTotal, store, useStore } from '../lib/store.js';
import { confirm } from '../lib/say.js';
import { Detail, Icon, IconLink, Row, Rows, Short, Top } from '../parts.jsx';
import { EditLink } from './edit.jsx';

export function Cards() {
  useStore();
  const used = store.data.cards.filter((c) => c.inUse);
  const off = store.data.cards.filter((c) => !c.inUse);
  const first = used[0] ?? off[0];
  const rows = (list) => <Rows>{list.map((c) => <Row key={c.id} to={pathOf('cards', c.id)} icon={c.kind === 'Bank account' ? 'bank' : 'cards'} title={c.name} tag={c.missing ? 'Missing' : c.differs ? 'Check' : null} small={cardLine(c)} chosen={store.wide && isAt(pathOf('cards', c.id))} />)}</Rows>;
  return (
    <Top title="Cards" onPageAfterIn={() => pickFirst(first && pathOf('cards', first.id))}>
      {used.length ? rows(used) : null}
      {first ? null : <div class="empty"><h2>No cards yet</h2><p>A card appears here when you add its first statement.</p></div>}
      {off.length ? <><BlockTitle>Not in use</BlockTitle>{rows(off)}</> : null}
    </Top>
  );
}

export function CardPage({ f7route }) {
  useStore();
  const c = card(+f7route.params.id);
  if (!c) return <Detail title="Not here"><div class="empty"><p>There is no such card.</p></div></Detail>;
  const url = `/api/cards/${c.id}`;
  const remove = (s) => confirm({
    title: 'Delete this statement?',
    text: `${s.span}. Its ${s.text} leave every total${s.shared.length ? `, for ${s.shared.map((id) => card(id)?.last4).join(' and ')} too` : ''}. To get them back, add the PDF again.`,
    yes: 'Delete',
    onYes: () => act(['DELETE', `/api/statements/${s.id}`], (d) => `Deleted. ${newTotal(d)}`),
  });
  const use = (inUse) => act(['POST', url, { inUse }], inUse ? 'Expecting its statements again' : 'No longer expecting its statements', ['POST', url, { inUse: !inUse }]);
  return (
    <Detail title={c.name} small={cardLine(c)} action={<EditLink id={c.id} />}>
      <Rows><Switch title="I still use this card" small={c.text} on={c.inUse} onSwitch={use} /></Rows>
      <BlockTitle>Statements</BlockTitle>
      <Short first={12} rows={c.statements.map((s) => <ListItem key={s.id} title={s.span} footer={s.differs ? 'Total differs from its PDF. Check it by hand' : s.text}><IconLink slot="after" icon="bin" label={`Delete statement ${s.span}`} onClick={() => remove(s)} /></ListItem>)} />
    </Detail>
  );
}

// It moves at once, and goes back when the server did not agree.
export function Switch({ icon, title, small, on, onSwitch }) {
  const [asked, ask] = useState(null);
  const shown = asked ?? on;
  const box = useRef();
  useLayoutEffect(() => { box.current.closest('li').querySelector('input').setAttribute('aria-label', title); }, []);
  const change = async (e) => {
    const next = e.target.checked;
    if (next === shown) return;
    ask(next);
    await onSwitch(next);
    ask(null);
  };
  return <ListItem title={<span ref={box}>{title}</span>} footer={small}>{icon ? <Icon slot="media" name={icon} /> : null}<Toggle slot="after" checked={shown} onChange={change} /></ListItem>;
}
