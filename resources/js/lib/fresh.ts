// An installed app stays open for days. It looks for new numbers, and for a new version of
// itself, whenever it comes back to the screen.
import { router } from '@inertiajs/vue3';
import { isOpen } from '@/lib/dialogs';
import { forgetPages, isKeeping } from '@/lib/offline';

const worker = navigator.serviceWorker; // https and localhost only
let seen = '';
let offline = false;
let version: string | null = null;

/** Called with every page that is shown. */
export function notice(page: { version: string | null; props: { offline?: number } }) {
    offline = !!page.props.offline;
    version ??= page.version;
}

/** The numbers are already new on the screen. What is kept for offline use is not. */
export function noticeChange() {
    seen = '';
    void check();
}

async function check() {
    let now: { stamp: string; version: string; pages: string[] };
    try {
        const res = await fetch('/api/offline', { headers: { Accept: 'application/json' } });
        if (res.status === 401) return await loggedOut();
        if (!res.ok) return;
        now = await res.json();
    } catch {
        return;
    }
    if (version && now.version !== version) {
        if (!isOpen.value) location.reload();
        return;
    }
    if (offline || (seen && seen !== now.stamp)) router.reload();
    seen = now.stamp;
    if (await isKeeping()) (await worker?.ready)?.active?.postMessage(now);
}

/**
 * The login ended somewhere else: on another device, or with a new password. A guest
 * must not read what this device kept, so it goes, and the server shows its login.
 */
async function loggedOut() {
    seen = '';
    await forgetPages().catch(() => {});
    if (!['/login', '/setup'].includes(location.pathname)) router.reload();
}

export async function start() {
    document.addEventListener('visibilitychange', () => {
        if (!document.hidden) void check();
    });
    addEventListener('online', () => void check());
    setInterval(() => {
        if (offline && !document.hidden) void check();
    }, 20_000);
    if (version) await worker?.register(`/sw.js?v=${version}`).catch(() => {});
    await check();
}
