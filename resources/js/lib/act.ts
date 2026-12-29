// Changes. The server answers each one with the screen it came from, so no number on it
// can be out of date, and with a message that already knows how to undo it.
import { router } from '@inertiajs/vue3';
import { markRaw } from 'vue';
import { toast } from 'vue-sonner';
import Message from '@/components/Message.vue';
import { noticeChange } from '@/lib/fresh';
import type { Change, Toast } from '@/types';

export const AWAY = 'Dooit is not answering. Check that it is running';
/** The server behind https is there, and the app is not. */
export const isAway = (status: number) => status >= 502 && status <= 504;

interface Action {
    label: string;
    press: () => void;
}

function show(message: Omit<Toast, 'undo'>, action?: Action, bad = false) {
    toast.dismiss(); // an older message is about older numbers
    const id = toast.custom(markRaw(Message), {
        duration: action ? 10_000 : 4_000,
        componentProps: {
            message,
            bad,
            action: action?.label,
            onGone: () => toast.dismiss(id),
            onPress: () => {
                toast.dismiss(id);
                action?.press();
            },
        },
    });
}

/** Says what the server said, with its Undo. */
export function say(message: Toast) {
    const { undo } = message;
    show(message, undo ? { label: 'Undo', press: () => void act(undo) } : undefined);
}

export const sayAway = () => show({ strong: 'Dooit is not answering.', text: '', small: 'Check that it is running' }, undefined, true);

export interface Sent {
    problem: string | null;
    /** No answer at all, so the same change can be sent again. */
    away: boolean;
    /** What the server said about each field, for a form that shows it next to the field. */
    errors: Record<string, string>;
    toast: Toast | null;
}

/**
 * Sends a change and returns how it went. The caller says it. stay keeps the page where it
 * is scrolled to: right for a row, wrong for a form that leads to its list.
 */
export function send({ method, url, data }: Change, stay = true): Promise<Sent> {
    return new Promise((resolve) => {
        const sent: Sent = { problem: AWAY, away: true, errors: {}, toast: null };
        router.visit(url, {
            method,
            data: data as Parameters<typeof router.post>[1],
            preserveScroll: stay || 'errors',
            preserveState: true,
            onSuccess: (page) => {
                Object.assign(sent, { problem: null, away: false, toast: page.flash?.toast ?? null });
                noticeChange();
            },
            onError: (errors) => {
                Object.assign(sent, { errors, away: false, problem: String(Object.values(errors)[0]) });
            },
            onHttpException: ({ status }) => {
                if (!isAway(status)) Object.assign(sent, { away: false, problem: 'Something went wrong. See the server log' });
                return false;
            },
            onNetworkError: () => false,
            onFinish: () => resolve(sent),
        });
    });
}

/**
 * Sends a change and says how it went. still is what stays true when it was not saved:
 * "Internet is still left to pay". again repeats the whole press.
 */
export async function act(change: Change, still = '', again: () => void = () => void act(change, still)) {
    const { problem, away, toast: said } = await send(change);
    if (problem) show({ strong: 'Not saved.', text: '', small: (away && still) || problem }, away ? { label: 'Try again', press: again } : undefined, true);
    else if (said) say(said);
    return !problem;
}
