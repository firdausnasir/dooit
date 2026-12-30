<script setup lang="ts">
// Every bill on a desktop, one box for each group, so that he sees what is what before he
// reads a word. The groups go from loud to quiet: see Look in lib/bills.ts. The columns
// stand in the same place in every box, and what he can press is the last one. on is the
// bill that is open beside it.
import { Link } from '@inertiajs/vue3';
import { useMediaQuery } from '@vueuse/core';
import { computed } from 'vue';
import BillAction from '@/components/BillAction.vue';
import DateTile from '@/components/DateTile.vue';
import EndedBills from '@/components/EndedBills.vue';
import GroupHead from '@/components/GroupHead.vue';
import Money from '@/components/Money.vue';
import Name from '@/components/Name.vue';
import { Button } from '@/components/ui/button';
import { BANK, SOON, assumedIn, catchUpAll, splitAhead } from '@/lib/bills';
import type { Look } from '@/lib/bills';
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
    look: Look;
    note?: string;
    rows: BillRow[];
}

const groups = computed(() => {
    const { overdue, next, ahead, done } = shown.value;
    const { soon, later } = splitAhead(ahead);
    const all: Group[] = [
        { id: 'overdue', title: 'Overdue', look: 'overdue', rows: overdue },
        { id: 'next', title: 'To pay', look: 'now', note: off.value ? 'Ticks are off' : 'Tick when paid', rows: next },
        { id: 'soon', title: 'Coming up', look: 'now', note: SOON, rows: soon },
        { id: 'later', title: 'Later', look: 'later', rows: later },
        { id: 'done', title: 'Done', look: 'done', note: assumedIn(done) ? BANK : '', rows: done },
    ];
    return all.filter(({ rows }) => rows.length);
});

const BOXES: Record<Look, string> = {
    overdue: 'panel ring-2 ring-more',
    now: 'panel',
    later: 'panel',
    done: 'rounded-[1.75rem] ring-1 ring-border',
};
const LOUD = { row: '*:h-18', name: 'text-[17px] font-semibold', when: 'font-semibold', amount: 'text-[17px] font-semibold' };
const ROWS: Record<Look, typeof LOUD> = {
    overdue: LOUD,
    now: LOUD,
    later: { row: '*:h-16', name: 'font-medium', when: '', amount: '' },
    done: { row: '*:h-13 text-muted-foreground', name: '', when: 'text-sm', amount: 'font-normal' },
};
// With less room, when it is due stands under the name, and how often it comes is on the bill.
const roomy = useMediaQuery('(min-width: 1280px)');
/** Set days, as in "Monthly, 1st and 15th", are on the bill itself. */
const about = (row: BillRow) => [row.repeats.split(', ')[0], row.subscription && 'Subscription'].filter(Boolean).join(', ');
</script>

<template>
    <section v-for="group in groups" :key="group.id" :data-move="group.id">
        <GroupHead :title="group.title" :count="group.rows.length" :look="group.look" :note="group.note">
            <template v-if="group.id === 'overdue' && shown.catchUp" #default>
                <Button variant="neon" size="pill" class="px-5" :disabled="off" @click="catchUpAll(shown.catchUp)">Catch up</Button>
            </template>
        </GroupHead>
        <div class="overflow-hidden" :class="BOXES[group.look]">
            <table :aria-label="group.title" class="w-full table-fixed border-separate border-spacing-0 text-[15px]">
                <colgroup>
                    <col class="w-18" />
                    <col />
                    <col v-if="roomy" class="w-[23%]" />
                    <col :class="roomy ? 'w-[23%]' : 'w-[26%]'" />
                    <col class="w-26" />
                </colgroup>
                <thead class="sr-only">
                    <tr>
                        <th scope="col">Date</th>
                        <th scope="col">Bill</th>
                        <th v-if="roomy" scope="col">When</th>
                        <th scope="col">Amount</th>
                        <th scope="col">Action</th>
                    </tr>
                </thead>
                <tbody>
                    <tr
                        v-for="(row, i) in group.rows"
                        :key="row.id"
                        :data-move="`${group.id}-${row.id}`"
                        class="*:py-2"
                        :class="[ROWS[group.look].row, { 'bg-accent': row.id === on, '*:border-t *:border-border/70': i }]"
                    >
                        <td class="pl-4"><DateTile :tile="row.tile" :look="group.look" /></td>
                        <td class="pr-3">
                            <Link
                                :href="`/bills/${row.id}`"
                                view-transition
                                :aria-current="row.id === on || undefined"
                                class="flex min-h-11 flex-col justify-center rounded-lg leading-snug decoration-quiet underline-offset-4 outline-none hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
                                :class="ROWS[group.look].name"
                            >
                                <Name :name="row.name" />
                                <span v-if="!roomy" class="text-[13px] font-normal text-muted-foreground">
                                    <template v-if="row.when">
                                        <b class="font-semibold text-foreground">{{ unbroken(row.when) }}</b>{{ row.date && `, ${unbroken(row.date)}` }}
                                    </template>
                                    <template v-else>{{ unbroken(row.day) }}</template>
                                    <span v-if="row.alsoDay" class="block">{{ unbroken(row.alsoDay) }}</span>
                                </span>
                                <span v-else-if="group.id !== 'done'" class="text-[13px] font-normal text-muted-foreground" :title="row.repeats">{{ about(row) }}</span>
                            </Link>
                        </td>
                        <td v-if="roomy" class="pr-3 leading-snug" :class="ROWS[group.look].when">
                            {{ unbroken(row.when || row.day) }}
                            <!-- The leaf has the day and the month, so only the rest of the date is here. -->
                            <span v-if="row.when && row.date" class="block text-[13px] font-normal text-muted-foreground">
                                <span class="sr-only">{{ unbroken(row.date) }}</span>
                                <span aria-hidden="true">{{ row.tile?.week || unbroken(row.date) }}</span>
                            </span>
                            <span v-if="row.alsoDay" class="block text-[13px] font-normal text-muted-foreground">{{ unbroken(row.alsoDay) }}</span>
                        </td>
                        <td class="text-right"><Money :value="row.amount" :last="row.tick?.last" :class="row.amount && ROWS[group.look].amount" /></td>
                        <td class="pr-4">
                            <span class="flex justify-end" :class="{ '-mr-1.5': row.tick }"><BillAction :row="row" :quiet="group.look === 'later'" /></span>
                        </td>
                    </tr>
                </tbody>
            </table>
        </div>
    </section>
    <EndedBills :rows="shown.ended" />
</template>
