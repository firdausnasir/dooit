// One dialog at a time, opened from anywhere. AppLayout shows it.
import { ref, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import type { Option } from '@/lib/text';
import type { Card } from '@/types';

export type Dialog =
    | { kind: 'add' }
    | { kind: 'card'; card: Card }
    | { kind: 'choose'; title: string; text?: string; value: string; options: Option[]; onPick: (value: string) => void }
    | { kind: 'confirm'; title: string; text: string; yes: string; onYes: () => void };

/** The last dialog stays here after it closed, so that it does not go empty on its way out. */
export const dialog = shallowRef<Dialog>();
export const isOpen = ref(false);
/** A new number for every dialog, so that each one starts fresh. */
export const turn = ref(0);

export function show(next: Dialog) {
    toast.dismiss(); // a message would cover the lower part of a drawer
    dialog.value = next;
    turn.value++;
    isOpen.value = true;
}

export const close = () => {
    isOpen.value = false;
};

export const choose = (props: Omit<Extract<Dialog, { kind: 'choose' }>, 'kind'>) => show({ kind: 'choose', ...props });
export const confirm = (props: Omit<Extract<Dialog, { kind: 'confirm' }>, 'kind'>) => show({ kind: 'confirm', ...props });
