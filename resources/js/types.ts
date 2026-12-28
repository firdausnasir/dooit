// What the server sends to the pages. Amounts and dates arrive as finished text, so
// nothing here ever does arithmetic on money.

export interface CardRef {
    id: number;
    name: string;
    line: string;
}

export interface MonthRow {
    ref: string;
    name: string;
    short: string;
    year: string;
    total: string;
    share: number;
    status: 'full' | 'waiting' | 'missing' | 'none';
    label: string;
}

export interface Month extends MonthRow {
    span: string;
    title: string;
    note: string;
    before: string;
    after: string;
    statements: (CardRef & { text: string; missing: boolean })[];
    cards: (CardRef & { amount: string; missing: boolean; differs: boolean })[];
    categories: { name: string; amount: string; share: number }[];
    compare: Compare | null;
    payment: { id: string; text: string } | null;
}

/** The total of a year, under the reel. */
export interface Year {
    year: string;
    total: string;
}

/** The last twelve months. average is of the complete ones, and empty without any. */
export interface Usual {
    total: string;
    average: string;
    months: number;
    full: number;
}

export interface Compare {
    with: string;
    diff: string;
    whole: boolean;
    now: string;
    was: string;
    cards: (CardRef & { diff: string; text: string })[];
}

export interface Card extends CardRef {
    own: string;
    bank: string;
    ownBank: string;
    printed: string;
    last4: string;
    kind: 'card' | 'account';
    sameBank: number;
    inUse: boolean;
    text: string;
    missing: boolean;
    differs: boolean;
    statements: Statement[];
}

export interface Statement {
    id: number;
    span: string;
    text: string;
    differs: boolean;
    shared: string[];
}

export interface Question {
    kind: 'use' | 'card' | 'transfer';
    id: string;
    card: number;
    line: string;
    label: string;
    amount: string;
    text: string;
    answer: string;
}

export interface Transaction {
    id: number;
    title: string;
    day: string;
    card: string;
    text: string;
    amount: string;
    group: string;
    own: string;
}

export interface Transactions {
    total: string;
    rows: Transaction[];
    next: string;
    out: number;
}

export interface Shop {
    id: number;
    name: string;
    category: string;
    usual: string;
}

declare module '@inertiajs/core' {
    interface InertiaConfig {
        flashDataType: { toast?: string };
        sharedPageProps: {
            auth?: { user: { name: string } | null };
            questions: Question[];
            newTotal: string;
            /** When this page was kept. Only there while the server is away, see sw.js. */
            offline?: number;
        };
    }
}
