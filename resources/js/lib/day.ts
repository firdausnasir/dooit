// Two dates that the server cannot send. Everything else about a date arrives as text.
const ZONE = 'Asia/Kuala_Lumpur';

/** Today in Malaysia, as a date field wants it: 2026-12-29. */
export const today = () => new Intl.DateTimeFormat('en-CA', { timeZone: ZONE, year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date());

/** When a page was kept on this device: 28 Dec, 14:05. */
export function savedAt(moment: number) {
    const parts = new Intl.DateTimeFormat('en-GB', { timeZone: ZONE, day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' }).formatToParts(moment);
    const part = (type: string) => parts.find((p) => p.type === type)?.value ?? '';
    return `${part('day')} ${part('month')}, ${part('hour')}:${part('minute')}`;
}

/** A date field gives 0002-12-05 while the year is being typed. */
export const isWhole = (day: string) => /^[12]\d{3}-\d{2}-\d{2}$/.test(day);

/** A date is never cut in two: "Paid 27 Dec, next 27 Jan" breaks after its comma. */
export const unbroken = (text: string) => text.replace(/ (?=\d)|(?<=\d) /g, '\u00A0');
