// What the windows and the forms share: sending what he filled in, and saying next to it
// what is wrong. What he typed is never touched.
import { computed, nextTick, ref, shallowRef } from 'vue';
import { say, send } from '@/lib/act';
import type { Sent } from '@/lib/act';
import { close } from '@/lib/dialogs';
import { press } from '@/lib/settle';
import type { Change } from '@/types';

export interface Problem {
    strong: string;
    text: string;
    away?: boolean;
}

function problemOf({ problem, away, errors }: Sent, isField: (name: string) => boolean): Problem | null {
    if (!problem) return null;
    if (away) return { strong: 'Not saved: no connection.', text: 'What you typed is kept. Try again.', away };
    if (errors.changed) return { strong: 'This pool has changed.', text: 'Check the amount.' };
    // A reason that has a field stands under that field.
    const [name] = Object.keys(errors);
    return name && isField(name) ? null : { strong: 'Not saved.', text: problem };
}

/** A button that is off while it saves loses the focus. It goes to what is wrong, or back to where it was. */
async function refocus(from: Element | null) {
    await nextTick();
    const box = from?.closest('[role="dialog"], form');
    const wrong = box?.querySelector<HTMLElement>('[aria-invalid="true"]');
    (wrong ?? (from as HTMLElement | null))?.focus();
}

/** isField tells which reasons the caller shows next to a field of its own. */
export function useSave(isField: (name: string) => boolean = () => false) {
    const busy = ref(false);
    const sent = shallowRef<Sent>();
    const errors = computed(() => sent.value?.errors ?? {});
    const alert = computed(() => (sent.value ? problemOf(sent.value, isField) : null));

    /** rows light up when it is saved, see lib/settle.ts. done runs before the message. */
    async function save(change: Change, rows: string[] = [], done = close, stay = true) {
        if (busy.value) return false;
        const from = document.activeElement;
        busy.value = true;
        const work = async () => {
            const now = await send(change, stay);
            sent.value = now;
            if (now.problem) return false;
            done();
            if (now.toast) say(now.toast);
            return true;
        };
        const saved = await press(rows, work);
        busy.value = false;
        if (!saved) void refocus(from);
        return saved;
    }
    return { busy, errors, alert, save };
}
