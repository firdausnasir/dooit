<script setup lang="ts">
// One pool: what it asks for and what can be done with it now, its balance, and what
// happened in each cycle.
import { Archive } from '@lucide/vue';
import { computed } from 'vue';
import Amount from '@/components/Amount.vue';
import Band from '@/components/Band.vue';
import Fill from '@/components/Fill.vue';
import LinkButton from '@/components/LinkButton.vue';
import ListHead from '@/components/ListHead.vue';
import PoolCycle from '@/components/PoolCycle.vue';
import Rows from '@/components/Rows.vue';
import { Button } from '@/components/ui/button';
import { act } from '@/lib/act';
import { show } from '@/lib/dialogs';
import { useOff } from '@/lib/offline';
import { closePool, pathOf, putIn, reopen, skip } from '@/lib/pools';
import type { PoolPage, PoolState } from '@/types';

const props = defineProps<{ pool: PoolPage }>();
const off = useOff();

interface Action {
    title: string;
    main?: boolean;
    to?: string;
    press?: () => void;
}
const row = computed(() => props.pool.row);
const other = (title: string): Action => ({ title, press: () => show({ kind: 'put', pool: row.value }) });
const edit = (title: string, main = false): Action => ({ title, main, to: `${pathOf(row.value)}/edit` });
const shut: Action = { title: 'Close this pool', press: () => void closePool(row.value) };

/** The buttons on the stage, for each state. */
const ACTIONS: Record<PoolState, () => Action[]> = {
    put: () => [
        { title: `I put in ${row.value.asks}`, main: true, press: () => putIn(row.value) },
        other('Other amount'),
        ...(props.pool.skipLabel ? [{ title: props.pool.skipLabel, press: () => void skip(row.value) }] : []),
    ],
    done: () => [other('Add money')],
    skipped: () => {
        const { undoSkip } = props.pool;
        return [other('Add money'), ...(undoSkip ? [{ title: 'Undo the skip', press: () => void act(undoSkip, `${row.value.name} is as it was`) }] : [])];
    },
    reached: () => [other('Add money'), shut],
    'no-goal': () => [other('Add money'), edit('Set a goal')],
    'no-date': () => [other('Add money'), edit('Set a date')],
    passed: () => [edit('Set a new date', true), other('Add money'), shut],
    closed: () => [{ title: 'Reopen', press: () => void reopen(row.value) }],
};
const actions = computed(() => ACTIONS[row.value.state]());
const lonely = computed(() => !['reached', 'passed', 'closed'].includes(row.value.state));
</script>

<template>
    <Band :top="pool.stage.top" :mood="pool.stage.mood" :flag="pool.stage.flag" :line="pool.stage.line">
        <Amount v-if="pool.stage.money" :value="pool.stage.money" look="stage" />
        <template v-else>{{ pool.stage.word }}</template>
        <template #foot>
            <template v-for="action in actions" :key="action.title">
                <LinkButton v-if="action.to" :href="action.to" :variant="action.main ? 'neon' : 'frost'" size="lg" :class="action.main ? 'col-span-2' : 'px-3'" :off="off">{{
                    action.title
                }}</LinkButton>
                <Button
                    v-else
                    :variant="action.main ? 'neon' : 'frost'"
                    size="lg"
                    class="tabular-nums"
                    :class="action.main ? 'col-span-2' : 'px-3'"
                    :disabled="off"
                    @click="action.press?.()"
                    >{{ action.title }}</Button
                >
            </template>
        </template>
    </Band>

    <section>
        <ListHead title="Balance" />
        <div class="panel p-5">
            <div class="flex flex-wrap items-baseline justify-between gap-x-3 gap-y-1">
                <Amount :value="row.balance" />
                <p class="text-[15px] text-muted-foreground tabular-nums">{{ row.goal ? `of ${row.goal}` : 'No goal' }}</p>
            </div>
            <Fill v-if="row.fill !== null" class="mt-4" :value="row.fill" thick />
            <div class="mt-3 flex min-h-11 items-center justify-between gap-3">
                <p class="text-[13px] text-muted-foreground">Updated {{ row.updated }}</p>
                <Button v-if="row.state !== 'closed'" variant="secondary" size="pill" :disabled="off" @click="show({ kind: 'balance', pool: row })">Correct balance</Button>
            </div>
        </div>
    </section>

    <Rows v-if="pool.cycles.length" title="Each cycle">
        <PoolCycle v-for="(cycle, i) in pool.cycles" :key="cycle.span" :cycle="cycle" :pool="row" :open="!i && !!cycle.entries.length" />
    </Rows>

    <Button v-if="lonely" variant="secondary" size="lg" class="w-full" :disabled="off" @click="closePool(row)"
        ><Archive class="size-4.5" aria-hidden="true" />Close this pool</Button
    >
</template>
