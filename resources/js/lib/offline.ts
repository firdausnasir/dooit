// The page's side of public/sw.js, which keeps a copy of the screens on this device.
// Browsers allow that on https and localhost only.
import { usePage } from '@inertiajs/vue3';
import { computed } from 'vue';
import { forgetDrafts } from '@/lib/drafts';

export const canKeep = isSecureContext && 'caches' in window;

/** The page is a copy from this device: he can look, not change. */
export function useOff() {
    const page = usePage();
    return computed(() => !!page.props.offline);
}

/** Removes the screens that are kept on this device. The server said: log in first. */
export async function forgetPages() {
    if (!canKeep) return;
    for (const name of await caches.keys()) if (name.startsWith('pages ')) await caches.delete(name);
}

/** Removes everything of the owner's from this device, for logging out. It never fails. */
export async function forget() {
    try {
        forgetDrafts();
        await forgetPages();
    } catch {
        // A browser that keeps nothing has nothing to remove.
    }
}
