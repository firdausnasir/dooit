// One line from the server about what he is filling in, asked when he stops typing. It is
// only a hint: when it does not come, nothing is said.
import { onScopeDispose, shallowRef, watch } from 'vue';

/** url gives null when there is nothing to ask yet. */
export function useHint<T>(url: () => string | null, none: T) {
    const hint = shallowRef(none);
    let timer: ReturnType<typeof setTimeout> | undefined;

    async function ask(address: string) {
        const res = await fetch(address, { headers: { Accept: 'application/json' } }).catch(() => null);
        const said = res?.ok ? ((await res.json().catch(() => none)) as T) : none;
        if (address === url()) hint.value = said; // he may have typed on
    }
    watch(
        url,
        (address) => {
            clearTimeout(timer);
            if (!address) hint.value = none;
            else timer = setTimeout(() => void ask(address), 300);
        },
        { immediate: true },
    );
    onScopeDispose(() => clearTimeout(timer));
    return hint;
}
