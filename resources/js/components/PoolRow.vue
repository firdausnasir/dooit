<script setup lang="ts">
// One pool in a list. Under the bills it is one low row with what to put in: another amount
// is on the page of the pool. On Pools it also has its balance and the day it last changed. A pool that asks for nothing is a lower row with one quiet
// button. The button stands at the right end of all of them.
import { Link } from '@inertiajs/vue3';
import { computed } from 'vue';
import Fill from '@/components/Fill.vue';
import Name from '@/components/Name.vue';
import OtherAmount from '@/components/OtherAmount.vue';
import PutButton from '@/components/PutButton.vue';
import { Button } from '@/components/ui/button';
import { useOff } from '@/lib/offline';
import { pathOf, reopen } from '@/lib/pools';
import { wide } from '@/lib/wide';
import type { PoolRow } from '@/types';

const props = defineProps<{ pool: PoolRow; place: 'bills' | 'pools'; on?: boolean }>();
const off = useOff();

// One order in the document for all of them: the name, the button or buttons, the sums.
// ask: with an amount to put in. rest: without. These say where each part stands.
const PHONE = {
    ask: {
        row: 'grid-cols-[minmax(0,1fr)_auto] gap-x-3 pt-1 pb-2',
        name: 'col-span-2 min-h-11 flex-wrap items-center justify-between gap-x-3',
        press: 'col-span-2 -mt-0.5 flex min-h-11 items-center justify-between gap-3',
        sums: 'col-span-2 mt-3 mb-1.5 grid grid-cols-[1fr_auto] gap-x-3 gap-y-2',
    },
    rest: {
        row: 'min-h-25 grid-cols-[minmax(0,1fr)_auto] gap-x-3 py-2.5',
        name: 'min-h-11 flex-col justify-end gap-0.5',
        press: 'row-span-2',
        sums: 'mt-0.5 self-start',
    },
};
const WIDE = 'min-w-0 min-h-11 flex-col justify-center gap-1';
const POOLS = {
    row: 'grid-cols-[minmax(0,1fr)_10.5rem] gap-x-6 gap-y-2 py-2.5 xl:grid-cols-[minmax(0,1fr)_minmax(0,13.75rem)_10.5rem]',
    name: WIDE,
    press: 'col-start-2 max-xl:row-span-2 grid justify-items-center *:first:w-full xl:col-start-3',
    sums: 'grid gap-y-1.5 max-xl:col-start-1 xl:col-start-2 xl:row-start-1',
};
const LOW = { row: 'min-h-16 grid-cols-[minmax(0,1fr)_auto] gap-3 py-1.5', name: WIDE, press: '', sums: '' };
const DESK = { ask: { ...POOLS, row: `min-h-27 ${POOLS.row}` }, rest: { ...POOLS, row: `min-h-22 ${POOLS.row}` } };
const look = computed(() => {
    const kind = props.pool.asks ? 'ask' : 'rest';
    if (props.place === 'bills') return LOW;
    return wide.value ? DESK[kind] : PHONE[kind];
});
const other = computed(() => !!props.pool.asks && props.place === 'pools');
const passed = computed(() => props.pool.state === 'passed');
</script>

<template>
    <li v-if="pool.state === 'closed'" class="flex min-h-16 items-center gap-3 px-4 py-2.5" :class="{ 'bg-accent': on }">
        <Link
            :href="pathOf(pool)"
            view-transition
            class="flex min-h-11 min-w-0 flex-1 flex-col justify-center rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
        >
            <span class="text-base leading-snug"><Name :name="pool.name" /></span>
            <span class="text-[13px] leading-snug text-muted-foreground">{{ pool.closed }}</span>
        </Link>
        <Button variant="secondary" size="pill" :disabled="off" :aria-label="`Reopen ${pool.name}`" @click="reopen(pool)">Reopen</Button>
    </li>
    <li v-else class="grid items-center px-4" :class="[look.row, { 'bg-accent [--secondary:var(--card)]': on }]">
        <Link
            :href="pathOf(pool)"
            view-transition
            :aria-current="on || undefined"
            class="flex rounded-lg outline-none focus-visible:ring-3 focus-visible:ring-ring/50"
            :class="look.name"
        >
            <span class="min-w-0 text-base leading-snug" :class="place === 'bills' ? 'font-medium' : 'font-semibold'"><Name :name="pool.name" /></span>
            <span v-if="pool.asks" class="text-[13px] leading-snug text-muted-foreground">
                <b v-if="pool.partIn" class="font-semibold text-foreground">{{ pool.partIn }}</b>
                <template v-else>{{ pool.cycles }}</template>
            </span>
            <span v-else class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[13px] leading-snug font-medium"
                ><span v-if="passed" class="flag">Date passed</span>{{ pool.says }}</span
            >
        </Link>
        <div :class="look.press">
            <!-- The amount is the main press. On a phone it stands at the right, after the quiet one. -->
            <OtherAmount v-if="other && !wide" :pool="pool" />
            <PutButton :pool="pool" :quiet="place === 'bills'" />
            <OtherAmount v-if="other && wide" :pool="pool" />
        </div>
        <div v-if="place === 'pools'" class="text-[13px] leading-snug text-muted-foreground" :class="look.sums">
            <Fill v-if="pool.asks && pool.fill !== null" class="col-span-full" :class="{ 'row-start-2': wide }" :value="pool.fill" />
            <p class="lg:text-[15px]">
                <span class="font-semibold text-foreground tabular-nums">MYR {{ pool.balance }}</span><template v-if="pool.goal"> of {{ pool.goal }}</template>
            </p>
            <p>Updated {{ pool.updated }}</p>
        </div>
    </li>
</template>
