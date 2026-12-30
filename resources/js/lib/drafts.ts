// A half-typed form, kept on this device: it is still there after another app, a refresh,
// a lost connection or a login that ran out. Saving, discarding and logging out remove it.
import { ref, watch } from 'vue';
import type { Ref } from 'vue';

export interface Draft<T> {
    fields: T;
    /** One for each new form, so that a form sent twice is one bill. */
    key: string;
    /** What an edit was opened with: the due date of a bill, or the cycles of a pool. */
    was: string;
}

const START = 'draft:';

/** Not crypto.randomUUID: that does not exist on plain http. */
const newKey = () => [...crypto.getRandomValues(new Uint8Array(16))].map((byte) => byte.toString(16).padStart(2, '0')).join('');

function stored<T>(name: string): Draft<T> | null {
    try {
        return JSON.parse(localStorage.getItem(name) ?? 'null');
    } catch {
        return null;
    }
}

/**
 * The fields of one form, with its draft on top when there is one. name is "bill:new" or
 * "pool:12", and start gives what the server sent.
 */
export function useDraft<T extends object>(name: string, start: () => { fields: T; was?: string }) {
    const at = START + name;
    const fresh = (): Draft<T> => ({ fields: { ...start().fields }, key: newKey(), was: start().was ?? '' });
    const kept = stored<T>(at);
    const draft = ref(fresh()) as Ref<Draft<T>>;
    if (kept) draft.value = { ...draft.value, ...kept, fields: { ...draft.value.fields, ...kept.fields } };
    const has = ref(!!kept);

    const remove = () => {
        localStorage.removeItem(at);
        has.value = false;
    };
    const keep = () => {
        if (JSON.stringify(draft.value.fields) === JSON.stringify(start().fields)) return remove();
        has.value = true;
        try {
            localStorage.setItem(at, JSON.stringify(draft.value));
        } catch {
            // The storage is full or closed. The form itself still works.
        }
    };
    watch(() => draft.value.fields, keep, { deep: true, flush: 'sync' });

    /** Back to what the server sent, with a new key. */
    const reset = () => {
        draft.value = fresh();
        remove();
    };
    return { draft, has, remove, reset };
}

export function forgetDrafts() {
    for (const key of Object.keys(localStorage)) if (key.startsWith(START)) localStorage.removeItem(key);
}
