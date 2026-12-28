// Files go to the server one at a time, so progress is real. A locked file stays here, in
// the browser, until its password is typed.
import { router } from '@inertiajs/vue3';
import { computed, reactive } from 'vue';
import { AWAY, isAway, say } from '@/lib/act';
import { isOpen, show } from '@/lib/dialogs';
import { noticeChange } from '@/lib/fresh';
import { token } from '@/lib/session';
import { plural } from '@/lib/text';
import type { CardRef } from '@/types';

export interface Chosen {
    id: number;
    name: string;
    file: File | null;
    status: 'queued' | 'reading' | 'saved' | 'replaced' | 'same' | 'locked' | 'unused' | 'failed';
    text: string;
    cards: (CardRef & { new: boolean })[];
}

const LIMIT = 20 * 1024 * 1024;
let next = 1;
let running = false;

export const files = reactive<Chosen[]>([]);
export const needsAnswer = (f: Chosen) => f.status === 'locked' || f.status === 'unused';
export const isAdded = (f: Chosen) => ['saved', 'replaced', 'same'].includes(f.status);
const isWaiting = (f: Chosen) => f.status === 'queued' || f.status === 'reading';
export const waiting = computed(() => files.filter(needsAnswer).length);
export const reading = computed(() => files.some(isWaiting));
export const summary = () => `${files.filter(isAdded).length} of ${plural(files.length, 'file')} added`;

/** AppLayout owns the file chooser. Anything else asks for it here. */
let chooser = () => {};
export const setChooser = (open: () => void) => {
    chooser = open;
};
export const chooseFiles = () => chooser();

/** Finished files leave the list. The ones that still need an answer stay. */
export function tidy() {
    if (!reading.value) files.splice(0, files.length, ...files.filter(needsAnswer));
}

export function addFiles(list: Iterable<File>) {
    const chosen = [...list].map((file): Chosen => {
        const large = file.size > LIMIT;
        return { id: next++, file: large ? null : file, name: file.name, status: large ? 'failed' : 'queued', text: large ? 'Larger than 20 MB' : '', cards: [] };
    });
    if (!chosen.length) return;
    tidy();
    files.push(...chosen);
    show({ kind: 'add' });
    void run();
}

async function run() {
    if (running) return;
    running = true;
    for (let f; (f = files.find((x) => x.status === 'queued'));) await upload(f);
    running = false;
    refresh();
    if (isOpen.value) return; // the dialog shows the result itself
    const text = summary();
    tidy();
    say(text);
}

/** The page behind the dialog, and the questions in it, follow the new statements. */
function refresh() {
    noticeChange();
    router.reload();
}

async function upload(f: Chosen, extra?: Record<string, string>) {
    if (!f.file) return;
    // A file that gets its password keeps its form on the screen meanwhile.
    if (!extra) f.status = 'reading';
    const form = new FormData();
    form.append('file', f.file, f.name);
    for (const [name, value] of Object.entries(extra ?? {})) form.append(name, value);
    try {
        const res = await fetch('/api/upload', { method: 'POST', body: form, headers: { Accept: 'application/json', 'X-XSRF-TOKEN': token() } }).catch(() => null);
        if (!res || isAway(res.status)) throw new Error(AWAY);
        if (res.status === 401) throw new Error('Log in again, then add the file again');
        const answer = await res.json();
        if (!res.ok) throw new Error(answer.error ?? 'Something went wrong');
        Object.assign(f, answer);
    } catch (e) {
        f.status = 'failed';
        f.text = (e as Error).message;
    }
    if (!needsAnswer(f)) f.file = null;
}

/** Tells whether the password opened the file. */
export async function unlock(f: Chosen, password: string, remember: boolean) {
    await upload(f, { password, remember: remember ? '1' : '' });
    if (f.status === 'locked') return false;
    // Statements from one bank share a password, so try it on the others.
    for (const other of files.filter((x) => x.status === 'locked')) await upload(other, { password });
    refresh();
    return true;
}

export async function confirmUnused(f: Chosen) {
    await upload(f, { unused: '1' });
    refresh();
}

export function skip(f: Chosen) {
    Object.assign(f, { status: 'failed', text: 'Skipped', file: null });
}
