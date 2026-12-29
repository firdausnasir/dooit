// What a press on a bill does, the same on Home, on Bills and on one bill.
import { act } from '@/lib/act';
import { show } from '@/lib/dialogs';
import { press } from '@/lib/settle';
import type { BillsList, CatchUp, Tick } from '@/types';

export const rowOf = (id: number) => `bill-${id}`;

/** One press for a bill with an amount. A window for one that varies, or with several dates. */
export function pay(name: string, tick: Tick) {
    const [first] = tick.dates;
    if (tick.kind !== 'one') return show({ kind: 'mark', title: name, groups: [{ bill: first.bill, name, last: tick.last, dates: tick.dates }] });
    const change = { method: 'post', url: '/ticks', data: { dates: [{ bill: first.bill, due: first.due }], paidOn: 'today' } } as const;
    void press([rowOf(first.bill)], () => act(change, `${name} is still left to pay`, () => pay(name, tick)));
}

export const catchUpAll = ({ groups }: CatchUp) => show({ kind: 'mark', title: 'Catch up', groups });

/** Next to the bills that are due after this cycle. */
export const EARLY = 'Paid one early? Tick it.';

/** Whether there is any bill at all, an ended one too. */
export const hasBills = ({ overdue, next, later, auto, paid, ended }: BillsList) => [overdue, next, later, auto.assumed, auto.coming, paid, ended].some((rows) => rows.length);
