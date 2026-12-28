// A modal adds a step to the history, so the Back of the phone closes it and nothing else.
let close = null;

export function opened(fn) {
  close = fn;
  if (!history.state?.modal) history.pushState({ ...history.state, modal: true }, '');
}
export function closed() {
  close = null;
  if (history.state?.modal) history.back();
}
addEventListener('popstate', () => {
  if (!close || history.state?.modal) return;
  const fn = close;
  close = null;
  fn();
});

// While something is open on top, the page behind it cannot be reached with the keyboard.
export const still = (on) => document.querySelectorAll('.view-main, .panel').forEach((e) => { e.inert = on; });
