// The answers for how often a bill comes. Most bills need one press. Custom opens the rest:
// any number of days, weeks, months or years, set days of a month, and weekends.
import type { BillFields } from '@/types';

export type Schedule = Pick<BillFields, 'repeat' | 'every' | 'on' | 'weekend'>;

const plain = (repeat: Schedule['repeat'], every = '1'): Schedule => ({ repeat, every, on: [], weekend: 'keep' });

export const READY: { value: string; label: string; to: Schedule }[] = [
    { value: 'once', label: 'Once', to: plain('once') },
    { value: 'week', label: 'Every week', to: plain('week') },
    { value: 'week2', label: 'Every 2 weeks', to: plain('week', '2') },
    { value: 'month', label: 'Every month', to: plain('month') },
    { value: 'month3', label: 'Every 3 months', to: plain('month', '3') },
    { value: 'month6', label: 'Every 6 months', to: plain('month', '6') },
    { value: 'year', label: 'Every year', to: plain('year') },
];

/** The ready answer that a bill has, or none. */
export function readyOf({ repeat, every, on, weekend }: Schedule) {
    if (on.length || weekend !== 'keep') return undefined;
    return READY.find(({ to }) => to.repeat === repeat && to.every === (every.trim() || '1'));
}

export const UNITS = [
    { value: 'day', one: 'day', more: 'days' },
    { value: 'week', one: 'week', more: 'weeks' },
    { value: 'month', one: 'month', more: 'months' },
    { value: 'year', one: 'year', more: 'years' },
] as const;

export const WEEKENDS = [
    { value: 'keep', label: 'Stays on that day' },
    { value: 'before', label: 'Moves to the Friday before' },
    { value: 'after', label: 'Moves to the Monday after' },
] as const;

export const KINDS = [
    { value: '', label: 'day' },
    { value: 'mon', label: 'Monday' },
    { value: 'tue', label: 'Tuesday' },
    { value: 'wed', label: 'Wednesday' },
    { value: 'thu', label: 'Thursday' },
    { value: 'fri', label: 'Friday' },
    { value: 'sat', label: 'Saturday' },
    { value: 'sun', label: 'Sunday' },
] as const;

/** 2fri is the 2nd Friday: which, and the kind of day. */
export function partsOf(set: string) {
    const [, which = '1', kind = ''] = /^(last|\d+)(\w*)$/.exec(set) ?? [];
    return { which, kind };
}

function ordinal(n: number) {
    const teen = n > 10 && n < 14;
    return `${n}${(!teen && [null, 'st', 'nd', 'rd'][n % 10]) || 'th'}`;
}

/** A month has 31 days at most, and always four of each day of the week. */
export const whichOf = (kind: string) => [...Array.from({ length: kind ? 4 : 31 }, (_, i) => ({ value: String(i + 1), label: ordinal(i + 1) })), { value: 'last', label: 'Last' }];

/** Puts the two parts together. There is no 15th Friday, so that becomes the last one. */
export function joined(which: string, kind: string) {
    return whichOf(kind).some(({ value }) => value === which) ? which + kind : `last${kind}`;
}
