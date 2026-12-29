// What a list does after a press. The ring fills at once, and the row stays for half a
// second after the answer. Then it goes, and what stood under it moves up. Until the list
// stands still a second press does nothing, so the next row is not ticked by mistake.
import { nextTick, onScopeDispose, ref, shallowRef, watch } from 'vue';

const STAY = 500;
const MOVE = 400;
const EASE = 'cubic-bezier(0.23, 1, 0.32, 1)';
const calm = matchMedia('(prefers-reduced-motion: reduce)');
const wait = (ms: number) => new Promise((done) => setTimeout(done, calm.matches ? 60 : ms));

/** The rows whose press is on its way, or has just landed: "bill-12", "pool-3". */
export const pressed = ref<string[]>([]);
let busy = false;
/** While true, the lists still show what was there before the press. */
let holding = false;
const held = new Set<() => void>();

/** Runs one press from start to standstill. work tells whether it was saved. */
export async function press(rows: string[], work: () => Promise<boolean>) {
    if (busy) return false;
    busy = holding = true;
    pressed.value = rows;
    const saved = await work().catch(() => false);
    if (saved && rows.length) await wait(STAY);
    holding = false;
    pressed.value = [];
    if (held.size) {
        move(() => held.forEach((show) => show()));
        held.clear();
        await wait(MOVE);
    }
    busy = false;
    return saved;
}

/** What a list shows of the props. It follows them, after a press a little later. */
export function useSettled<T>(source: () => T) {
    const shown = shallowRef(source());
    const show = () => (shown.value = source());
    watch(source, () => (holding ? held.add(show) : move(show)));
    onScopeDispose(() => held.delete(show));
    return shown;
}

const parts = () => [...document.querySelectorAll<HTMLElement>('[data-move]')];

/** Changes the lists, and lets everything with data-move travel from its old place to its new one. */
function move(change: () => void) {
    const before = new Map(parts().map((el) => [el.dataset.move, el.getBoundingClientRect().top]));
    const row = document.activeElement?.closest('[data-move]');
    const next = row?.nextElementSibling;
    const place = row ? controls(row).indexOf(document.activeElement as HTMLElement) : -1;
    change();
    void nextTick(() => {
        if (row && !row.isConnected) refocus(next, place);
        if (!calm.matches) travel(before);
    });
}

const controls = (row: Element) => [...row.querySelectorAll<HTMLElement>('a[href], button:not([disabled])')];

/** The focus was in a row that is gone. It goes to the same place in the row that came there: from ring to ring. */
function refocus(next: Element | null | undefined, place: number) {
    const rest = next?.isConnected ? controls(next) : [];
    const same = rest[place] ?? rest.at(-1);
    (same ?? document.querySelector<HTMLElement>('h1'))?.focus({ preventScroll: true });
}

function travel(before: Map<string | undefined, number>) {
    const moved = new Map<Element | null, number>();
    for (const el of parts()) {
        const old = before.get(el.dataset.move);
        if (old === undefined) {
            el.animate([{ opacity: 0 }, { opacity: 1 }], { duration: MOVE, easing: EASE });
            continue;
        }
        const by = old - el.getBoundingClientRect().top;
        moved.set(el, by);
        // A row is carried along by the part around it, so it only travels the rest.
        const rest = by - (moved.get(el.parentElement?.closest('[data-move]') ?? null) ?? 0);
        if (Math.abs(rest) > 0.5) el.animate([{ transform: `translateY(${rest}px)` }, { transform: 'none' }], { duration: MOVE, easing: EASE });
    }
}
