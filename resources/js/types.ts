/* oxlint-disable typescript/no-redundant-type-constituents -- Day | '' says that it can be empty, which string alone does not. */
// What the server sends to the pages. Amounts and dates arrive as finished text.
// Money has two decimals and no currency: "1,450.00". The interface writes MYR next to it.
import type { Method } from '@inertiajs/core';

export type Money = string;
/** 2026-12-29. Only sent back to the server, never shown. */
export type Day = string;

/** A change that the server has already worded. The interface sends it as it is. */
export interface Change {
    method: Exclude<Method, 'get'>;
    url: string;
    data?: Record<string, unknown>;
}

/** One message. strong and text are one sentence: "Internet" + " is paid." */
export interface Toast {
    strong: string;
    text: string;
    small: string;
    undo: Change | null;
}

/** calm: pale blue. more: pink, something is overdue. less: lime, nothing is left. */
export type Mood = 'calm' | 'more' | 'less';

export interface CycleNow {
    day: number;
    span: string; // 25 Dec to 24 Jan
    until: string; // 24 Jan
}

// ---------- Bills

/** The large count on Home and on Bills. */
export interface Hero {
    /** left: count is above 0. nothing: all ticked. auto: no bill to tick. none: no bill yet. */
    kind: 'left' | 'nothing' | 'auto' | 'none';
    count: number;
    /** Digits of the longest count this cycle can show. Sets the size, so 10 to 9 moves nothing. */
    digits: number;
    mood: Mood;
    /** Two lines: "bills left" and "to pay". */
    words: [string, string];
    /** "2 overdue", "None overdue" or empty. Bold, in front of line. */
    lead: string;
    /** "until 24 Jan", "Next: 3 Feb", "Your bills pay themselves". */
    line: string;
}

/** What is left to pay. sum is null when no amount is known. */
export interface Left {
    sum: Money | null;
    /** "+ 2 that vary", "2 that vary" when sum is null, or empty. */
    vary: string;
}

export interface TickDate {
    bill: number;
    due: Day;
    label: string; // 8 Oct
    /** Filled in when the bill has its own amount, otherwise empty. */
    amount: Money | '';
}

export interface Tick {
    /** one: one press, paid today. ask: asks the amount first. many: lists the dates first. */
    kind: 'one' | 'ask' | 'many';
    /** Due after this cycle, so it is not in the count. */
    early: boolean;
    /** Last known amount, "143.20", or empty. Only ever a hint. */
    last: Money | '';
    dates: TickDate[];
}

export interface BillRow {
    id: number;
    name: string;
    subscription: boolean;
    repeats: string; // Weekly, Monthly, Every 3 months, Yearly
    /** null: it varies. */
    amount: Money | null;
    /** Strong: "In 3 days", "3 unpaid since 8 Oct", "Overdue, 5 Dec". Empty on a Paid row. */
    when: string;
    /** Phone, after when: "Fri 1 Jan", "18 Mar 2027", "Assumed paid 5 Jan", "Paid today, next 29 Jan". */
    date: string;
    /** Table: the same without the weekday. */
    day: string;
    /** Overdue rows: "Also due 20 Jan, MYR 160.00". Otherwise empty. */
    also: string;
    /** Table: "Also due 20 Jan". */
    alsoDay: string;
    overdue: boolean;
    tick: Tick | null;
    /** On a Paid row. */
    undo: Change | null;
    /** On an assumed payment: the button "Not paid?". */
    notPaid: Change | null;
}

/** The window behind "Catch up", and behind a tick with several dates. */
export interface CatchUp {
    bills: number;
    payments: number;
    groups: { bill: number; name: string; last: Money | ''; dates: TickDate[] }[];
}

/** Everything on Bills. Bills/Show and Bills/Form have it too, for the table beside them. */
export interface BillsList {
    hero: Hero;
    left: Left;
    cycle: CycleNow;
    /** Overdue bills. They are part of the count, and not in next. */
    overdue: BillRow[];
    /** Only with two or more overdue bills. */
    catchUp: CatchUp | null;
    next: BillRow[];
    later: BillRow[];
    auto: {
        /** Assumed paid in this cycle, by date. */
        assumed: BillRow[];
        /** Still to come, by date. */
        coming: BillRow[];
        /** "News, 2 Jan", or empty. */
        first: string;
    };
    paid: BillRow[];
    ended: BillRow[];
}

export interface Payment {
    due: Day;
    label: string; // Due 5 Dec
    text: string; // Paid 4 Dec, Assumed paid 29 Nov
    /** null: saved without one, "No amount". */
    amount: Money | null;
    /** For the window that corrects it. */
    paidOn: Day;
    correctUrl: string; // PATCH
    /** Takes back the press that paid it. payments is how many of this bill go with it. */
    undo: { change: Change; payments: number } | null;
    notPaid: Change | null;
}

export interface BillPage {
    row: BillRow;
    stage: {
        mood: Mood;
        top: string; // Next, Tue 5 Jan
        big: string; // In 7 days, Assumed paid, 3 unpaid, Overdue, Ended
        line: string; // The amount varies. / MYR 149.00. Next Fri 29 Jan
        /** For "Mark paid" or "Mark 3 paid". null: no such button. */
        tick: Tick | null;
        notPaid: Change | null;
        undoNotPaid: Change | null;
    };
    payments: Payment[]; // newest first
    howPaid: string; // I tick it, Pays by itself
    ends: string; // Ends 5 Mar, or empty
    ended: boolean;
    note: { text: string; link: string | null } | null;
}

export interface BillFields {
    name: string;
    due: Day | '';
    repeat: string;
    pays: 'tick' | 'auto';
    amount: string;
    subscription: boolean;
    ends: Day | '';
    note: string;
}

export interface BillForm {
    /** null: a new bill. */
    id: number | null;
    fields: BillFields;
    dueWas: Day | '';
    dueMin: Day;
    dueMax: Day;
    today: Day;
    repeats: { value: string; label: string }[];
    /** "22 bills saved", or empty. */
    saved: string;
    /** What a delete takes with it: "Water and 5 past payments", or empty. */
    deletes: string;
}

/** GET /api/bill-hint. */
export interface BillHint {
    /** "Overdue", or empty. Shown on the flag, in front of text. */
    flag: string;
    /** "since 5 Dec. Paid it? Enter the next date.", "Assumed paid since 5 Dec", or empty. */
    text: string;
    /** "3 overdue dates go away when you save", or empty. */
    replaces: string;
}

// ---------- Pools

export type PoolState = 'put' | 'done' | 'skipped' | 'reached' | 'no-goal' | 'no-date' | 'passed' | 'closed';

export interface PoolRow {
    id: number;
    name: string;
    state: PoolState;
    /** Sent back with every change. Not for reading. */
    seen: string;
    /** Still to put in this cycle. null in every state but "put". */
    asks: Money | null;
    /** "by 5 Mar 2027", or empty. */
    by: string;
    /** "MYR 150.00 is in" when a part is in and it still asks, or empty. */
    partIn: string;
    /** "Done for this cycle", "MYR 300.00 to go", "Goal reached", "No goal". Empty in state "put". */
    says: string;
    balance: Money;
    goal: Money | null;
    /** 0 to 100, for the bar. null without a goal. Never shown as a number. */
    fill: number | null;
    updated: string; // 3 Dec, today
    /** "Closed 28 Dec with MYR 80.00", or empty. */
    closed: string;
}

/** Everything on Pools. Pools/Show and Pools/Form have it too. */
export interface PoolsList {
    cycle: CycleNow;
    /** null when nothing is left to put in. */
    total: Money | null;
    ask: PoolRow[];
    others: PoolRow[];
    closed: PoolRow[];
}

export interface PoolEntry {
    id: number;
    kind: 'amount' | 'correction' | 'opening' | 'skip';
    /** "MYR 150.00", "Corrected, MYR 100.00 less", "Started with MYR 600.00", "The rest". */
    text: string;
    day: string; // today, 3 Dec, skipped today
    /** For the window that changes an amount. null: it is fixed. */
    change: { url: string; amount: Money } | null;
    remove: Change | null;
}

export interface PoolCycle {
    span: string; // 25 Dec to now, 25 Nov to 24 Dec
    balance: Money;
    /** "MYR 200.00 put in. Corrected, MYR 100.00 less", "Nothing put in", "Skipped". */
    text: string;
    entries: PoolEntry[];
}

export interface PoolPage {
    row: PoolRow;
    stage: {
        mood: Mood;
        /** "Date passed", on the pink flag in front of top, or empty. */
        flag: string;
        top: string; // To put in this cycle, This cycle, In it now
        /** One of the two is there. */
        money: Money | null;
        word: string; // Done, Skipped, Goal reached
        line: string; // MYR 150.00 is in. Goal by 20 Jul 2027
    };
    /** "Skip this cycle", "Skip the rest", or empty when nothing is still to put in. */
    skipLabel: string;
    undoSkip: Change | null;
    cycles: PoolCycle[]; // newest first
    /** What a delete takes with it: "Holiday and 12 amounts". */
    deletes: string;
}

export interface PoolFields {
    name: string;
    balance: string; // only for a new pool
    goal: string;
    by: Day | '';
}

export interface PoolForm {
    id: number | null;
    fields: PoolFields;
    today: Day;
    deletes: string;
}

/** GET /api/pool-hint. */
export interface PoolHint {
    /** "400.00", or empty. */
    amount: Money | '';
    /** "to put in each cycle, for 21 cycles." */
    text: string;
}

// ---------- The props of each page

export interface HomeIndexProps {
    hero: Hero;
    left: Left;
    cycle: CycleNow;
    overdue: BillRow[];
    catchUp: CatchUp | null;
    /** Five, and any more on the same day as the fifth. */
    next: BillRow[];
    /** How many more there are in Bills. 0: no link. */
    more: number;
    savings: {
        /** empty: no pool. quiet: nothing is suggested. ask: rows. done: all in or skipped. */
        kind: 'empty' | 'quiet' | 'ask' | 'done';
        total: Money | null;
        /** Into how many pools. */
        pools: number;
        rows: PoolRow[]; // up to five
        /** Active pools that are not in rows. */
        more: number;
    };
    /** null without a bill that pays by itself. */
    auto: { assumed: number; all: number } | null;
}
export interface HomeFirstProps {
    cycle: CycleNow;
}
export interface BillsIndexProps {
    list: BillsList;
}
export interface BillsShowProps {
    list: BillsList;
    bill: BillPage;
}
export interface BillsFormProps {
    list: BillsList;
    form: BillForm;
}
export interface PoolsIndexProps {
    list: PoolsList;
}
export interface PoolsShowProps {
    list: PoolsList;
    pool: PoolPage;
}
export interface PoolsFormProps {
    list: PoolsList;
    form: PoolForm;
}
export interface Passkey {
    id: number;
    name: string; // Apple Passwords
    added: string; // 28 Dec
}
export interface SettingsIndexProps {
    cycle: CycleNow;
    /** The cycle that holds today, for each start day. 31 of them. */
    days: { day: number; span: string }[];
    passkeys: Passkey[];
}
// Auth/Login: no props of its own. Auth/Setup: none. Error: { error: { status: number } }.

declare module '@inertiajs/core' {
    interface InertiaConfig {
        flashDataType: { toast?: Toast };
        sharedPageProps: {
            auth?: { user: { name: string } | null };
            /** When this page was saved. Only there while the server is away, see sw.js. */
            offline?: number;
        };
    }
}
