// Changes. The server answers each one with the screen it came from, so no number on it
// can be out of date.
import { router } from '@inertiajs/vue3';
import { toast } from 'vue-sonner';
import { noticeChange } from '@/lib/fresh';

export interface Change {
    method: 'post' | 'put' | 'patch' | 'delete';
    url: string;
    data?: Record<string, string | number | boolean | null>;
}

export const AWAY = 'Dooit is not answering. Check that it is running';
/** The server behind https is there, and the app is not. */
export const isAway = (status: number) => status >= 502 && status <= 504;

export function say(text: string, undo?: () => void) {
    toast.dismiss(); // an older message is about older numbers
    toast(text, { duration: undo ? 10_000 : 4_000, action: undo && { label: 'Undo', onClick: undo } });
}

/**
 * Sends a change and returns what went wrong, or null. The caller says it. errors has
 * what the server said about each field, for a form that shows it next to the field.
 */
export function send({ method, url, data }: Change): Promise<{ problem: string | null; text: string; errors: Record<string, string> }> {
    return new Promise((resolve) => {
        let problem: string | null = AWAY;
        let text = '';
        let errors: Record<string, string> = {};
        router.visit(url, {
            method,
            data,
            preserveScroll: true,
            preserveState: true,
            onSuccess: (page) => {
                problem = null;
                text = page.flash?.toast ?? '';
                noticeChange();
            },
            onError: (found) => {
                errors = found;
                problem = String(Object.values(found)[0]);
            },
            onHttpException: ({ status }) => {
                problem = isAway(status) ? AWAY : 'Something went wrong. See the server log';
                return false;
            },
            onNetworkError: () => false,
            onFinish: () => resolve({ problem, text, errors }),
        });
    });
}

/** Sends a change and says how it went. back is the change that undoes it. */
export async function act(change: Change, back?: Change) {
    const { problem, text } = await send(change);
    say(problem ?? text, problem || !back ? undefined : () => void undo(back));
    return !problem;
}

async function undo(change: Change) {
    const { problem } = await send(change);
    say(problem ?? 'Undone');
}
