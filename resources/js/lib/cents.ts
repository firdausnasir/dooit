// The only arithmetic on money in the browser: what a window says will follow, while he
// types. Whole cents, read digit by digit from the text, never a float. The server reads
// the same text by the same table, and decides.

/** What he typed. null: nothing, and the field decides what that means. */
export type Typed = { cents: number; problem?: undefined } | { cents?: undefined; problem: string } | null;

const MOST = 9_999_999_999; // 99,999,999.99
const ONLY_NUMBERS = 'Only numbers, like 12.35.';

const whole = (digits: string) => digits.split('').reduce((sum, digit) => sum * 10 + (digit.charCodeAt(0) - 48), 0);

function problemOf(text: string): string {
    if (/[-\u2212]/.test(text)) return 'An amount cannot have a minus.';
    if (!/^[\d.,]+$/.test(text) || !/\d/.test(text) || text.split('.').length > 2) return ONLY_NUMBERS;
    const [front, decimals = ''] = text.split('.');
    // A comma counts only in front of three digits: 12,5 must never become 125.
    if (decimals.includes(',') || (front.includes(',') && !/^\d{1,3}(,\d{3})+$/.test(front))) return 'Use a dot for the cents, like 12.35.';
    return decimals.length > 2 ? 'Two decimals at most, like 12.35.' : '';
}

export function read(typed: string): Typed {
    const text = typed.trim();
    if (!text) return null;
    const problem = problemOf(text);
    if (problem) return { problem };
    const [front, decimals = ''] = text.replaceAll(',', '').split('.');
    const cents = whole(front) * 100 + whole(decimals.padEnd(2, '0'));
    return cents > MOST ? { problem: '99,999,999.99 at most.' } : { cents };
}

/** Cents of an amount that the server wrote. */
export const centsOf = (money: string) => read(money)?.cents ?? 0;

/** 125050 is "1,250.50". Only for amounts of zero or more. */
export function write(cents: number): string {
    const digits = String(cents).padStart(3, '0');
    return `${digits.slice(0, -2).replace(/\B(?=(\d{3})+$)/g, ',')}.${digits.slice(-2)}`;
}
