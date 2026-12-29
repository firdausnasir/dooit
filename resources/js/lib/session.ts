// The browser's side of the login.
import { router } from '@inertiajs/vue3';
import { forget } from '@/lib/offline';

/**
 * Logs out. What this device kept goes first, so that nothing stays behind when the
 * request is lost on the way. It goes again afterwards, because the service worker may
 * have been in the middle of keeping a page.
 */
export async function logout() {
    await forget();
    router.post('/logout', undefined, { onFinish: () => void forget() });
}
