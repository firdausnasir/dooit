export const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;

export const pathOf = (...parts: (string | number)[]) => `/${parts.map(encodeURIComponent).join('/')}`;
export const monthPath = (month: string, ...parts: (string | number)[]) => pathOf('months', month, ...parts);

/**
 * How a link goes from one month to another: the page stays, with its scroll and what was
 * opened on it, and the months that were looked at do not pile up behind the back button.
 */
export const STAY = { replace: true, preserveState: true, preserveScroll: true } as const;

/**
 * The name two pages give to the same thing, so that it moves from its place on one to
 * its place on the other.
 */
export const sharedName = (kind: string, id: string | number) =>
    `${kind}-${String(id)
        .toLowerCase()
        .replace(/[^a-z0-9]+/g, '-')}`;

const ending = (n: number) => (n > 3 && n < 21 ? 'th' : (['th', 'st', 'nd', 'rd'][n % 10] ?? 'th'));

export const ordinal = (n: number) => `${n}${ending(n)}`;

/** What a payment can be. The values are the ones that the server knows. */
export const ANSWERS: Option[] = [
    { value: 'own', title: 'My own account', small: 'Not counted' },
    { value: 'card', title: 'Paying a card', small: 'Not counted' },
    { value: 'loan', title: 'A loan', small: 'Counted, under Loans' },
    { value: 'other', title: 'Someone else', small: 'Counted' },
];

export interface Option {
    value: string;
    title: string;
    small?: string;
}
