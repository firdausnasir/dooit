// The modal after files are chosen: progress, what was added, and then the
// questions, one at a time. Everything is finished here, in one place.
import { useEffect, useState } from 'preact/hooks';
import { ListItem, Progressbar } from 'framework7-react';
import { go, pathOf } from '../lib/nav.js';
import { card, cardLine, newTotal, plural, redraw, request, say, store } from '../lib/store.js';
import { Form, Main, Modal, Options, PasswordField, Plain, Row, Rows, closeModal } from '../parts.jsx';
import { confirmUnused, isAdded, needsAnswer, reading, skip, summary, unlock } from '../lib/upload.js';

export const ANSWERS = [
  ['own', 'My own account', 'Not counted'],
  ['card', 'Paying a card', 'Not counted'],
  ['loan', 'A loan', 'Counted, under Loans'],
  ['other', 'Someone else', 'Counted'],
];

// One modal for the whole flow, so going from files to questions never closes it.
export function Add() {
  const questions = useQuestions();
  const { list, at } = questions;
  useEffect(() => { document.querySelector('.modal-head')?.focus({ preventScroll: true }); }, [at, !!list]);
  if (list) return <Modal title={questions.title} footer={questions.footer} onClosed={tidy}>{questions.body}</Modal>;

  const { files } = store;
  const done = files.filter((f) => f.status !== 'queued' && f.status !== 'reading').length;
  const busy = reading();
  const n = store.data.questions.length;
  const title = busy ? `Reading ${Math.min(done + 1, files.length)} of ${files.length}` : files.every(needsAnswer) ? `${plural(files.length, 'file')} to open` : summary();
  // While a file waits for an answer, its own button is the only main one.
  const footer = busy ? null : files.some(needsAnswer) ? <Plain onClick={closeModal}>Later</Plain> : n
    ? <><Main onClick={questions.start}>{`Next: ${plural(n, 'question')}`}</Main><Plain onClick={closeModal}>Later</Plain></>
    : <Main onClick={closeModal}>Done</Main>;
  return (
    <Modal title={title} footer={footer} onClosed={tidy}>
      {busy ? <div class="reading" role="progressbar" aria-label="Files read" aria-valuemin={0} aria-valuemax={files.length} aria-valuenow={done}><Progressbar progress={Math.max(2, (done / files.length) * 100)} /></div> : null}
      <Results files={files} />
    </Modal>
  );
}

// Finished files leave the list. The ones that still need an answer stay.
function tidy() {
  if (reading()) return;
  const added = store.files.some(isAdded);
  store.files = store.files.filter(needsAnswer);
  if (added) say(newTotal(store.data));
}

// What needs you comes first. Then one row for each card, however many files it had.
function Results({ files }) {
  const found = new Map();
  for (const f of files) for (const c of f.cards) {
    const row = found.get(c.id) ?? { files: 0, text: f.text };
    found.set(c.id, { files: row.files + 1, text: row.text, new: row.new || c.new });
  }
  const cards = [...found].map(([id, row]) => ({ ...row, card: card(id) })).filter((r) => r.card).sort((a, b) => !!b.new - !!a.new);
  const same = files.filter((f) => f.status === 'same').length;
  const problems = [...files.filter(needsAnswer), ...files.filter((f) => f.status === 'failed')];
  if (!problems.length && !cards.length && !same) return null;
  return (
    <>
      {problems.length ? <Rows>{problems.map((f) => <File key={f.id} file={f} />)}</Rows> : null}
      {cards.length || same ? <Rows>{cards.map((r) => <Row key={r.card.id} title={r.card.name} icon="cards" tag={r.new ? 'New card' : null} small={`${cardLine(r.card)}. ${r.files > 1 ? plural(r.files, 'statement') : r.text}`} chevron={r.new} onClick={r.new ? () => { closeModal(); setTimeout(() => go(pathOf('cards', r.card.id)), 450); } : undefined} />)}
      {same ? <Row icon="check" title={plural(same, 'file')} small="Already added before" /> : null}</Rows> : null}
    </>
  );
}

function File({ file: f }) {
  if (f.status === 'locked') {
    const open = async ({ password, remember }) => {
      if (!password) return 'Type the password';
      if (!await unlock(f, password, remember)) return 'That password did not open it';
    };
    return <><Row icon="lock" look title={f.name} small="It needs a password" /><li class="answer"><Form action="Open" onSave={open}><PasswordField name="password" label="PDF password" /><ListItem checkbox name="remember" value="1" defaultChecked title="Remember it" /></Form></li></>;
  }
  if (f.status === 'unused') {
    return <><Row icon="ask" look title="Was this card not used?" small={f.text} /><li class="answer"><div class="actions pair"><Main onClick={() => confirmUnused(f)}>Not used</Main><Plain onClick={() => skip(f)}>Skip file</Plain></div></li></>;
  }
  return <Row icon="warn" look title={f.name} small={f.text} />;
}

// The list is fixed once it starts, so an answered question can be opened again.
function useQuestions() {
  const [list, setList] = useState(store.files.length ? null : store.data.questions);
  const [at, move] = useState(0);
  const [given, give] = useState({});
  const start = () => { setList(store.data.questions); move(0); give({}); };
  if (!list) return { list, at, start };
  const q = list[at];
  if (!q) return { list, at, start, title: 'Nothing to answer', footer: <Main onClick={closeModal}>Done</Main>, body: <p class="note">Everything is answered.</p> };

  const next = (answers = given) => {
    if (at + 1 < list.length) return move(at + 1);
    closeModal();
    if (Object.keys(answers).length) say(newTotal(store.data));
  };
  const answer = (value) => request('POST', '/api/answers', { id: q.id, answer: value });
  const save = async (value) => {
    try {
      if (q.kind === 'use') store.data = await request('POST', `/api/cards/${q.card}`, value === 'yes' ? { keep: true, inUse: true } : { inUse: false });
      else if (value !== 'add') store.data = await answer(value);
      else if (given[at]) store.data = await answer('');
    } catch (e) {
      return say(e.message);
    }
    const answers = { ...given, [at]: value };
    give(answers);
    redraw();
    next(answers);
  };
  const ask = {
    use: { title: `Still using ${q.label}?`, answers: [['yes', 'Yes', 'Dooit keeps expecting its statements'], ['no', 'No', 'What you spent on it stays']] },
    card: { title: 'You paid a card that is not here', answers: [['add', 'I will add its statements', 'The month stays incomplete until then'], ['count', 'Count it as spent', `Adds ${q.amount}`]] },
    transfer: { title: 'What was this transfer?', answers: ANSWERS },
  }[q.kind];
  return {
    list, at, start,
    title: list.length > 1 ? `Question ${at + 1} of ${list.length}` : 'One question',
    footer: <div class="pair"><Plain disabled={!at} onClick={() => move(at - 1)}>Back</Plain><Plain onClick={() => next()}>Skip</Plain></div>,
    body: (
      <div key={at}>
        <h3 class="ask">{ask.title}</h3>
        <Rows><Row title={q.kind === 'card' ? 'Card payment' : q.label} small={[card(q.card) && cardLine(card(q.card)), q.text].filter(Boolean).join('. ')} value={q.amount} /></Rows>
        <Options options={ask.answers} value={given[at]} onPick={save} />
      </div>
    ),
  };
}
