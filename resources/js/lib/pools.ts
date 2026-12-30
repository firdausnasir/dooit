// What a press on a pool does, the same under the bills, on Pools and on one pool.
import { usePage } from '@inertiajs/vue3';
import { act } from '@/lib/act';
import { press } from '@/lib/settle';
import type { BillsIndexProps, PoolRow, PoolsList, PoolsShowProps } from '@/types';

export const rowOf = (id: number) => `pool-${id}`;
export const pathOf = (pool: PoolRow) => `/pools/${pool.id}`;

/** One press on "I put in 200.00": what the pool still asks for, today. */
export function putIn(pool: PoolRow) {
    const change = { method: 'post', url: `${pathOf(pool)}/amounts`, data: { amount: pool.asks, rest: false, seen: pool.seen } } as const;
    void press([rowOf(pool.id)], () => act(change, `${pool.name} is as it was`, () => putIn(pool)));
}

export const skip = (pool: PoolRow) => act({ method: 'post', url: `${pathOf(pool)}/skips`, data: { seen: pool.seen } }, `${pool.name} is as it was`);
export const closePool = (pool: PoolRow) => act({ method: 'post', url: `${pathOf(pool)}/closing` }, `${pool.name} is still open`);
export const reopen = (pool: PoolRow) => act({ method: 'delete', url: `${pathOf(pool)}/closing` }, `${pool.name} is still closed`);

/** The same from the server, for a pool that has left the page while its window was open. */
export async function askPool(pool: PoolRow): Promise<PoolRow> {
    try {
        const version = usePage().version ?? '';
        const res = await fetch(pathOf(pool), { headers: { 'X-Inertia': 'true', 'X-Inertia-Version': version, 'X-Requested-With': 'XMLHttpRequest' } });
        return res.ok ? (await res.json()).props.pool.row : pool;
    } catch {
        return pool;
    }
}

/** The pool as the page shows it now. An open window reads it here, never from a copy. */
export function findPool(id: number): PoolRow | undefined {
    const { savings, list, pool } = usePage().props as unknown as Partial<BillsIndexProps & PoolsShowProps>;
    const rows = [pool?.row, ...(savings?.rows ?? []), ...(list && 'ask' in list ? [...list.ask, ...list.others, ...list.closed] : [])];
    return rows.find((row) => row?.id === id);
}

/** He puts it in with his bank, outside Dooit. */
export const MOVED = 'Tap after you move it';

/** Everything that was asked is in, or skipped. Pools that never ask say nothing about that. */
export const isAllIn = ({ ask, others }: PoolsList) => !ask.length && others.some(({ state }) => state === 'done' || state === 'skipped');
