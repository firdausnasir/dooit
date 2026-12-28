export const plural = (n: number, word: string) => `${n} ${word}${n === 1 ? '' : 's'}`;

export const pathOf = (...parts: (string | number)[]) => `/${parts.map(encodeURIComponent).join('/')}`;
export const monthPath = (month: string, ...parts: (string | number)[]) => pathOf('months', month, ...parts);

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
