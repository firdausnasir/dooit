// What a press on a bill does, the same in the list and on one bill.
import { act } from '@/lib/act';
import { show } from '@/lib/dialogs';
import { press } from '@/lib/settle';
import type { BillRow, BillsList, CatchUp, Tick } from '@/types';

export const rowOf = (id: number) => `bill-${id}`;

/** One press for a bill with an amount. A window for one that varies, or with several dates. */
export function pay(name: string, tick: Tick) {
    const [first] = tick.dates;
    if (tick.kind !== 'one') return show({ kind: 'mark', title: name, groups: [{ bill: first.bill, name, last: tick.last, dates: tick.dates }] });
    const change = { method: 'post', url: '/ticks', data: { dates: [{ bill: first.bill, due: first.due }], paidOn: 'today' } } as const;
    void press([rowOf(first.bill)], () => act(change, `${name} is still left to pay`, () => pay(name, tick)));
}

export const catchUpAll = ({ groups }: CatchUp) => show({ kind: 'mark', title: 'Catch up', groups });

/**
 * How loud a bill is. overdue: pink. now: it is to pay, or due in the next seven days, and
 * stands in full ink. later: a quiet date. done: a check, and no box of its own.
 */
export type Look = 'overdue' | 'now' | 'later' | 'done';

/** The bills that are coming up, as the ones of the next seven days and the rest. */
export const splitAhead = (ahead: BillRow[]) => ({ soon: ahead.filter((row) => row.soon), later: ahead.filter((row) => !row.soon) });
export const SOON = 'Next 7 days';

/** Above the bills that Dooit takes for paid. */
export const BANK = 'Dooit cannot see your bank, so it assumes. If one did not go through, press Not paid?';
export const assumedIn = (rows: BillRow[]) => rows.filter((row) => row.notPaid).length;

/** Whether there is any bill at all, an ended one too. */
export const hasBills = ({ overdue, next, ahead, done, ended }: BillsList) => [overdue, next, ahead, done, ended].some((rows) => rows.length);
