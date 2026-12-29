<script setup lang="ts">
// Every bill on a desktop: one table with one heading row, so that more than twenty can be
// looked over in columns. What he can press is the last column on every row. on is the
// bill that is open beside it.
import { Link } from '@inertiajs/vue3';
import { useMediaQuery } from '@vueuse/core';
import { computed } from 'vue';
import BillAction from '@/components/BillAction.vue';
import EndedBills from '@/components/EndedBills.vue';
import Money from '@/components/Money.vue';
import Name from '@/components/Name.vue';
import { Button } from '@/components/ui/button';
import { EARLY, catchUpAll } from '@/lib/bills';
import { unbroken } from '@/lib/day';
import { useOff } from '@/lib/offline';
import { useSettled } from '@/lib/settle';
import type { BillRow, BillsList } from '@/types';

const props = defineProps<{ list: BillsList; on?: number }>();
const off = useOff();
const shown = useSettled(() => props.list);

interface Group {
    id: string;
    title: string;
    note: string;
    rows: BillRow[];
}

const leftNote = computed(() => {
    const { hero } = shown.value;
    if (hero.kind !== 'left') return hero.line;
    return off.value ? 'Ticks are off' : 'Tick when paid';
});
const groups = computed(() => {
    const { overdue, next, later, auto, paid, cycle, hero } = shown.value;
    const all: Group[] = [
        { id: 'overdue', title: 'Overdue', note: '', rows: overdue },
        { id: 'next', title: overdue.length ? 'Next to pay' : 'Left to pay', note: leftNote.value, rows: next },
        { id: 'later', title: `After ${cycle.until}`, note: `Not in the count. ${EARLY}`, rows: later },
        { id: 'auto', title: 'Pays by itself', note: 'Dooit assumes. If one did not go through, press Not paid?', rows: [...auto.assumed, ...auto.coming] },
        { id: 'paid', title: 'Paid', note: 'In this cycle', rows: paid },
    ];
    // "Left to pay 0" stays: it says that he is done.
    return all.filter(({ id, rows }) => rows.length || (id === 'next' && hero.kind === 'nothing'));
});

const COLUMNS = [
    { name: 'Bill', look: 'w-[29%] pl-5 text-left xl:w-[27%]' },
    { name: 'When', look: 'w-[27%] text-left xl:w-[25%]' },
    { name: 'Repeats', look: 'w-[13%] text-left' },
    { name: 'Amount', look: 'w-[25%] pr-3 text-right xl:w-[21%]' },
];
// Repeats is there when there is room for five columns. The heading rows span all of them,
// so the table has to know.
const roomy = useMediaQuery('(min-width: 1280px)');
const columns = computed(() => COLUMNS.filter(({ name }) => roomy.value || name !== 'Repeats'));
</script>

<template>
    <div v-if="groups.length" class="panel overflow-hidden">
        <table aria-label="Bills" class="w-full table-fixed border-separate border-spacing-0 text-[15px]">
            <thead>
                <tr>
                    <th v-for="column in columns" :key="column.name" scope="col" class="h-10 text-[13px] font-medium text-muted-foreground" :class="column.look">
                        {{ column.name }}
                    </th>
                    <th scope="col"><span class="sr-only">Action</span></th>
                </tr>
            </thead>
            <tbody v-for="group in groups" :key="group.id" :data-move="group.id">
                <tr>
                    <th scope="rowgroup" :colspan="columns.length + 1" class="h-13 border-t border-border/70 bg-muted/50 py-1 pr-3 pl-5 text-left font-normal">
                        <span class="flex items-center gap-2">
                            <span v-if="group.id === 'overdue'" class="size-2.5 rounded-full bg-more" aria-hidden="true" />
                            <span class="shrink-0 text-[17px] font-bold whitespace-nowrap">{{ group.title }}</span>
                            <span class="text-[15px] font-medium text-muted-foreground tabular-nums">{{ group.rows.length }}</span>
                            <span class="flex-1" />
                            <Button v-if="group.id === 'overdue' && shown.catchUp" variant="neon" size="pill" class="px-5" :disabled="off" @click="catchUpAll(shown.catchUp)">
                                Catch up
                            </Button>
                            <span v-else class="text-right text-[13px] leading-snug text-muted-foreground">{{ group.note }}</span>
                        </span>
                    </th>
                </tr>
                <tr
                    v-for="row in group.rows"
                    :key="row.id"
                    :data-move="`${group.id}-${row.id}`"
                    class="[&>td]:h-14 [&>td]:border-t [&>td]:border-border/70 [&>td]:py-1 [&>td]:pr-3"
                    :class="{ 'bg-accent': row.id === on }"
                >
                    <td class="pl-5">
                        <Link
                            :href="`/bills/${row.id}`"
                            view-transition
                            :aria-current="row.id === on || undefined"
                            class="flex min-h-11 flex-col justify-center rounded-lg font-medium decoration-quiet underline-offset-4 outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
                        >
                            <Name :name="row.name" />
                            <span v-if="row.subscription" class="text-[13px] leading-tight font-normal text-muted-foreground">Subscription</span>
                        </Link>
                    </td>
                    <td>
                        <b v-if="row.when" class="font-semibold">{{ unbroken(row.when) }}</b>
                        {{ ' ' }}<span class="text-muted-foreground">{{ unbroken(row.day) }}</span>
                        <span v-if="row.alsoDay" class="block text-[13px] leading-tight text-muted-foreground">{{ unbroken(row.alsoDay) }}</span>
                    </td>
                    <td v-if="roomy" class="text-muted-foreground">{{ row.repeats }}</td>
                    <td class="text-right"><Money :value="row.amount" :last="row.tick?.last" /></td>
                    <td>
                        <span class="flex justify-end" :class="{ '-mr-1': row.tick }"><BillAction :row="row" /></span>
                    </td>
                </tr>
            </tbody>
        </table>
    </div>
    <EndedBills :rows="shown.ended" />
</template>
