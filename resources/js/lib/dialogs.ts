// One window at a time, opened from anywhere. AppLayout shows it.
import { ref, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import type { CatchUp, Payment, PoolRow } from '@/types';

export type Dialog =
    /** One date with its amount, or several dates in a list. */
    | { kind: 'mark'; title: string; groups: CatchUp['groups'] }
    | { kind: 'payment'; name: string; payment: Payment }
    | { kind: 'put'; pool: PoolRow }
    | { kind: 'balance'; pool: PoolRow }
    | { kind: 'amount'; pool: PoolRow; url: string; amount: string; day: string }
    | { kind: 'cycle' }
    | { kind: 'password' }
    | { kind: 'passkey' }
    | { kind: 'delete'; what: string; onYes: () => void };

/** The last window stays here after it closed, so that it does not go empty on its way out. */
export const dialog = shallowRef<Dialog>();
export const isOpen = ref(false);
/** A new number for every window, so that each one starts fresh. */
export const turn = ref(0);

export function show(next: Dialog) {
    toast.dismiss(); // a message would cover a part of the window
    dialog.value = next;
    turn.value++;
    isOpen.value = true;
}

export const close = () => {
    isOpen.value = false;
};
