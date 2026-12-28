import { BlockTitle, ListInput, ListItem } from 'framework7-react';
import { isAt, pickFirst } from '../lib/nav.js';
import { canKeep, isKeeping, setKeeping } from '../lib/offline.js';
import { act, isOffline, load, newTotal, redraw, request, say, set, store, useStore } from '../lib/store.js';
import { confirm } from '../lib/say.js';
import { Detail, Form, IconLink, Icon, Main, PasswordField, Row, Rows, Top, choose } from '../parts.jsx';
import { ANSWERS } from './add.jsx';
import { Switch } from './cards.jsx';

const ending = (n) => (n > 3 && n < 21 ? 'th' : ['th', 'st', 'nd', 'rd'][n % 10] ?? 'th');
const DAYS = Array.from({ length: 31 }, (_, i) => [String(i + 1), `${i + 1}${ending(i + 1)}`]);
const THEMES = [['auto', 'Automatic'], ['light', 'Light'], ['dark', 'Dark']];
const nameIn = (options, value) => options.find(([v]) => v === value)?.[1];

const Pick = ({ title, small, icon, options, value, onPick }) => <Row chevron icon={icon} title={title} small={small} value={nameIn(options, value) ?? value} onClick={() => choose({ title, options, value, onPick })} />;

export function Settings() {
  useStore();
  const { passwords, keyMissing, shops, answers, cycleDay, cycleText, stored } = store.data;
  const setDay = (day) => act(['POST', '/api/cycle', { day }], (d) => (d.months.length ? newTotal(d) : 'Saved'), ['POST', '/api/cycle', { day: cycleDay }]);
  const at = (id) => ({ to: `/settings/${id}/`, chosen: store.wide && isAt(`/settings/${id}/`) });
  return (
    <Top title="Settings" onPageAfterIn={() => pickFirst('/settings/passwords/')}>
      <Rows>
        <Pick icon="calendar" title="Cycle starts on the" small={cycleText} options={DAYS} value={String(cycleDay)} onPick={(d) => setDay(+d)} />
        <Pick icon="moon" title="Theme" small="On this device" options={THEMES} value={localStorage.getItem('theme') ?? 'auto'} onPick={setTheme} />
      </Rows>
      <BlockTitle>Statements</BlockTitle>
      <Rows>
        <Row {...at('passwords')} icon="lock" title="PDF passwords" small={keyMissing ? 'Key file missing' : 'For locked statements'} value={String(passwords.length || 'None')} />
        {shops.length ? <Row {...at('shops')} icon="tag" title="Shop categories" small="Shops you moved" value={String(shops.length)} /> : null}
        {answers.length ? <Row {...at('transfers')} icon="compare" title="Transfers" small="Your answers" value={String(answers.length)} /> : null}
      </Rows>
      <BlockTitle>Your data</BlockTitle>
      <Rows>
        <Row icon="server" title="Kept on your own server" small={stored} />
        {canKeep ? <Switch icon="phone" title="Offline copy" small="Last numbers, on this device" on={isKeeping()} onSwitch={setOffline} /> : null}
        <Save title="Spreadsheet" small="Every transaction, as CSV" href="/api/export.csv" />
        <Save title="Backup" small="The whole database" href="/api/backup" />
      </Rows>
    </Top>
  );
}

const Save = ({ title, small, href }) => (
  <li><a class="item-link item-content external no-chevron" href={href} download onClick={(e) => { if (isOffline()) e.preventDefault(); }}><div class="item-media"><Icon name="save" /></div><div class="item-inner"><div class="item-title">{title}<div class="item-footer">{small}</div></div></div></a></li>
);

// See theme.js.
function setTheme(choice) {
  if (choice === 'auto') localStorage.removeItem('theme');
  else localStorage.setItem('theme', choice);
  dispatchEvent(new Event('theme'));
  redraw();
}

async function setOffline(on) {
  await setKeeping(on);
  if (on) await load();
  redraw();
  say(on ? 'Saved on this device' : 'Removed from this device');
}

export function Shops() {
  useStore();
  const { shops, categories } = store.data;
  const move = (s, category) => act(['POST', '/api/category', { id: s.id, category }], category ? `Now in ${category}` : `Back in ${s.usual}`, ['POST', '/api/category', { id: s.id, category: s.category }]);
  const pick = (s) => choose({ title: 'Change category', text: s.name, value: s.category, options: [...categories.filter((c) => c !== s.usual).map((c) => [c, c]), ['', 'Undo my choice', `Back to ${s.usual}`]], onPick: (c) => move(s, c) });
  return (
    <Detail title="Shop categories">
      {shops.length ? <Rows>{shops.map((s) => <Row key={s.id} chevron title={s.name} small={`Usually ${s.usual}`} value={s.category} onClick={() => pick(s)} />)}</Rows> : <div class="empty"><p>Nothing here.</p></div>}
    </Detail>
  );
}

export function Transfers() {
  useStore();
  const answer = (q, value) => act(['POST', '/api/answers', { id: q.id, answer: value }], newTotal, ['POST', '/api/answers', { id: q.id, answer: q.answer }]);
  const optionsOf = (q) => [...(q.kind === 'card' ? [['count', 'Counted as spent']] : ANSWERS), ['', 'Ask me again']];
  const { answers } = store.data;
  return (
    <Detail title="Transfers">
      {answers.length ? <Rows>{answers.map((q) => <Row key={q.id} chevron title={q.label} small={`${q.amount}, ${q.text}`} value={nameIn(optionsOf(q), q.answer)} onClick={() => choose({ title: 'What was this transfer?', text: `${q.label}, ${q.amount}`, value: q.answer, options: optionsOf(q), onPick: (v) => answer(q, v) })} />)}</Rows> : <div class="empty"><p>Nothing here.</p></div>}
    </Detail>
  );
}

export function Passwords() {
  useStore();
  const { passwords, keyMissing, banks } = store.data;
  const clear = () => confirm({ title: 'Clear every saved password?', text: 'You type each one again when a file needs it.', yes: 'Clear', onYes: () => act(['DELETE', '/api/passwords'], 'Passwords cleared') });
  const remove = (p) => confirm({ title: 'Remove this password?', text: `Locked files from ${p.bank} will ask for it again.`, yes: 'Remove', onYes: () => act(['DELETE', `/api/passwords/${p.id}`], 'Password removed') });
  const add = async ({ bank, password }) => {
    if (!password) return 'Type the password';
    try {
      set({ data: await request('POST', '/api/passwords', { bank, password }) });
      say('Password saved');
    } catch (e) {
      return e.message;
    }
  };
  return (
    <Detail title="PDF passwords">
      {keyMissing ? <><p class="note">The saved passwords cannot be read, because their key file is missing. Put it back and restart Dooit, or clear them.</p><div class="actions"><Main onClick={clear}>Clear passwords</Main></div></> : (
        <>
          {passwords.length ? <Rows>{passwords.map((p) => <ListItem key={p.id} title={p.bank} footer={p.text}><Icon slot="media" name="lock" /><IconLink slot="after" icon="bin" label={`Remove password for ${p.bank}`} onClick={() => remove(p)} /></ListItem>)}</Rows> : null}
          <BlockTitle>Add a password</BlockTitle>
          <Form key={passwords.length} action="Save password" onSave={add}>
            <ListInput type="select" label="Bank" name="bank">{[...banks.map((b) => [b.id, b.name]), ['', 'Any bank']].map(([v, t]) => <option key={v} value={v}>{t}</option>)}</ListInput>
            <PasswordField name="password" label="Password" />
          </Form>
        </>
      )}
    </Detail>
  );
}
