// What the pages are made of: Framework7 components, set up the same way everywhere.
import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks';
import { Badge, Button, Link, List, ListInput, ListItem, NavRight, NavTitle, Navbar, Page, Popup, Progressbar, Sheet } from 'framework7-react';
import { ICONS } from './icons.js';
import { closed, opened, still } from './lib/back.js';
import { hush } from './lib/say.js';
import { set, store, useStore } from './lib/store.js';

export const Icon = ({ name, slot, class: c = '' }) => <i slot={slot} class={`icon glyph ${c}`} aria-hidden="true" dangerouslySetInnerHTML={{ __html: ICONS[name] }} />;

export const Amount = ({ children }) => <p class="amount" style={{ '--length': children.length }}><span>RM</span> <b>{children}</b></p>;

// Framework7 leaves out what a screen reader needs: headings, and names for Back and for
// what is typed. This adds them after each drawing.
export function useNames(box) {
  useLayoutEffect(() => {
    const el = box.current?.el ?? box.current;
    if (!el) return;
    const set = (find, name, value) => el.querySelectorAll(find).forEach((e) => e.setAttribute(name, value(e)));
    set('.navbar .title', 'role', () => 'heading');
    set('.navbar .title', 'aria-level', () => 1);
    set('.navbar .title', 'tabindex', () => -1);
    set('.block-title', 'role', () => 'heading');
    set('.block-title', 'aria-level', () => 2);
    set('.navbar .back', 'aria-label', () => 'Back');
    set('.item-input :is(input, select)', 'aria-label', (e) => e.closest('.item-input').querySelector('.item-label').textContent);
  });
}

// A page that is opened from a list. Back is there on a phone, and on a desktop when it
// was opened from another detail.
export function Detail({ title, small, deep, action, children, ...rest }) {
  useStore();
  const box = useRef();
  useNames(box);
  return (
    <Page {...rest} ref={box}>
      <Navbar title={title} subtitle={small} backLink={!store.wide || deep ? 'Back' : false}>{action ? <NavRight>{action}</NavRight> : null}</Navbar>
      {children}
    </Page>
  );
}

// A page of the tab bar.
export function Top({ title, children, ...rest }) {
  const box = useRef();
  useNames(box);
  return <Page hideToolbarOnScroll {...rest} ref={box}><Navbar><NavTitle>{title}</NavTitle></Navbar>{children}</Page>;
}

// The one row. to opens a page, onClick does something. look is yellow: it needs you.
export function Row({ title, small, value, tag, icon, look, to, onClick, chosen, share, children, ...rest }) {
  const press = to ?? (onClick ? '#' : false);
  return (
    <ListItem link={press} reloadDetail={to && !rest.deep ? true : undefined} title={title} footer={small} after={value} selected={chosen} noChevron={!to && !rest.chevron} onClick={onClick} className={share != null ? 'share' : rest.className}>
      {icon ? <Icon slot="media" name={icon} class={look ? 'look' : ''} /> : null}
      {tag ? <Badge slot="after-start" color="yellow">{tag}</Badge> : null}
      {share != null ? <Progressbar slot="inner" progress={share} /> : null}
      {children}
    </ListItem>
  );
}
export const Rows = ({ children, ...rest }) => <List strong inset dividers {...rest}><ul>{children}</ul></List>;

export const IconLink = ({ icon, label, onClick, slot }) => <span slot={slot}><Link href="#" iconOnly className="tool" aria-label={label} title={label} onClick={onClick}><Icon name={icon} /></Link></span>;

// A list that is long shows its first rows.
export function Short({ first, rows, ...rest }) {
  const [all, showAll] = useState(false);
  const open = all || rows.length <= first + 1;
  return <Rows {...rest}>{open ? rows : rows.slice(0, first)}{open ? null : <Row className="more" title={`Show all ${rows.length}`} onClick={() => showAll(true)} />}</Rows>;
}

let shut = () => {};
export const closeModal = () => shut();

// Something to finish or to choose: a sheet on a phone, a window on a desktop.
export function Modal({ title, footer, onClosed, children }) {
  const box = useRef();
  const from = useRef(document.activeElement);
  const [open, setOpen] = useState(false);
  const wide = useRef(store.wide).current;
  const over = useRef(false);
  useEffect(() => {
    const timer = setTimeout(() => setOpen(true), 20);
    opened(() => setOpen(false));
    still(true);
    hush(); // an older message would lie on top of the choices
    shut = () => setOpen(false);
    return () => clearTimeout(timer);
  }, []);
  const gone = () => {
    if (over.current) return;
    over.current = true;
    closed();
    still(false);
    set({ modal: null });
    onClosed?.();
    if (from.current?.isConnected) from.current.focus({ preventScroll: true });
  };
  useLayoutEffect(() => {
    const el = box.current?.closest('.popup, .sheet-modal');
    el.setAttribute('role', 'dialog');
    el.setAttribute('aria-modal', 'true');
    el.setAttribute('aria-label', title);
  }, [title]);
  const focus = () => box.current?.focus({ preventScroll: true });
  const inside = (
    <>
      <header class="modal-head" ref={box} tabIndex={-1}><h2>{title}</h2><Button round tonal className="done" onClick={() => setOpen(false)}>Close</Button></header>
      <div class="modal-body">{children}</div>
      {footer ? <footer class="modal-foot">{footer}</footer> : null}
    </>
  );
  return wide
    ? <Popup className="modal" opened={open} closeOnEscape onPopupOpened={focus} onPopupClosed={gone}>{inside}</Popup>
    : <Sheet className="modal" opened={open} backdrop closeByBackdropClick swipeToClose swipeHandler=".modal-head" closeOnEscape onSheetOpened={focus} onSheetClosed={gone}>{inside}</Sheet>;
}

// One answer out of a list. options: [value, title, small]
export const choose = (props) => set({ modal: { name: 'choose', ...props } });
export function Choose({ title, text, options, value, onPick }) {
  const pick = (v) => { closeModal(); if (v !== value) onPick(v); };
  return <Modal title={title}>{text ? <p class="note">{text}</p> : null}<Options options={options} value={value} onPick={pick} /></Modal>;
}
// A press picks, also on what is already chosen. On a keyboard the arrows only move, and
// Enter or Space picks, so that all choices can be read first.
export function Options({ options, value, onPick }) {
  const moving = useRef(false);
  const pick = (e) => {
    const at = [...e.currentTarget.querySelectorAll('input')].indexOf(e.target);
    if (at >= 0 && !moving.current) onPick(options[at][0]);
  };
  const type = (e) => {
    moving.current = e.code.startsWith('Arrow');
    if (!['Enter', 'NumpadEnter', 'Space'].includes(e.code)) return;
    e.preventDefault();
    pick(e);
  };
  return (
    <div onClick={pick} onKeyDown={type} onPointerDown={() => { moving.current = false; }}>
      <Rows>{options.map(([v, t, s]) => <ListItem key={v} radio radioIcon="end" name="choice" value={v} title={t} footer={s} checked={v === value} />)}</Rows>
    </div>
  );
}

// onSave gets the fields and returns an error text, or nothing when it worked.
export function Form({ action, onSave, children }) {
  const form = useRef();
  useNames(form);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  const submit = async (e) => {
    e.preventDefault();
    if (busy) return;
    setBusy(true);
    const problem = await onSave(Object.fromEntries(new FormData(form.current)));
    setBusy(false);
    setError(problem ?? '');
    if (problem) form.current?.querySelector('input:not([type=checkbox])')?.focus();
  };
  return (
    <form ref={form} noValidate onSubmit={submit}>
      <Rows>{children}</Rows>
      {error ? <p class="note error" role="alert">{error}</p> : null}
      <div class="actions"><Main submit disabled={busy}>{action}</Main></div>
    </form>
  );
}
export const Main = ({ submit, disabled, onClick, children }) => <Button fill large round type={submit ? 'submit' : 'button'} disabled={disabled} onClick={onClick}>{children}</Button>;
export const Plain = ({ disabled, onClick, children }) => <Button tonal large round type="button" disabled={disabled} aria-disabled={disabled || undefined} onClick={disabled ? undefined : onClick}>{children}</Button>;

export const TextField = ({ label, name, value, placeholder, max, hint }) => (
  <ListInput type="text" label={label} name={name} defaultValue={value} placeholder={placeholder} maxlength={max} info={hint} autocomplete="off" spellcheck="false" clearButton />
);
export function PasswordField({ label, name }) {
  const [shown, show] = useState(false);
  return (
    <ListInput type={shown ? 'text' : 'password'} label={label} name={name} autocomplete="off" autocapitalize="none" spellcheck="false" className="password">
      <button slot="content-end" type="button" class="reveal" aria-pressed={shown} aria-label="Show password" onClick={() => show(!shown)}>{shown ? 'Hide' : 'Show'}</button>
    </ListInput>
  );
}
