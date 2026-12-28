// The short messages and the questions with two answers, both from Framework7. Texts can
// have the names of shops in them, so they are never put on the page as HTML.
import { f7 } from 'framework7-react';
import { still } from './back.js';

const voice = document.createElement('div'); // reads the messages to a screen reader
voice.className = 'sr';
voice.setAttribute('role', 'status');
document.body.append(voice);

let last = null;
export const hush = () => last?.close();
export function say(text, undo) {
  last?.close();
  const toast = f7.toast.create({ text: ' ', closeButton: !!undo, closeButtonText: 'Undo', closeTimeout: undo ? 10000 : 4000, destroyOnClose: true, cssClass: 'message', on: { closeButtonClick: undo } });
  toast.el.querySelector('.toast-text').textContent = text;
  toast.el.setAttribute('role', 'region');
  toast.el.setAttribute('aria-label', 'Message');
  toast.on('close', () => { if (last === toast) last = null; });
  last = toast.open();
  voice.textContent = '';
  setTimeout(() => { voice.textContent = text; }, 50);
}

export function confirm({ title, text, yes, onYes }) {
  const from = document.activeElement;
  const dialog = f7.dialog.create({
    title: ' ', text: ' ', closeByBackdropClick: true, destroyOnClose: true,
    buttons: [{ text: 'Keep' }, { text: yes, strong: true, color: 'red', onClick: onYes }],
    on: { close: () => still(false), closed: () => from?.isConnected && from.focus({ preventScroll: true }) },
  });
  const { el } = dialog;
  el.querySelector('.dialog-title').textContent = title;
  el.querySelector('.dialog-text').textContent = text;
  el.setAttribute('role', 'alertdialog');
  el.setAttribute('aria-label', title);
  el.setAttribute('aria-modal', 'true');
  dialog.open();
  still(true);
  el.querySelector('.dialog-button')?.focus({ preventScroll: true });
}
