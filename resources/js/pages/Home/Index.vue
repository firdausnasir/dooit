<script setup lang="ts">
// What is left to pay, then what to put in. The stage follows a press at once, and the
// lists under it follow when the ring has been seen, see lib/settle.ts.
import { Head } from '@inertiajs/vue3';
import Amount from '@/components/Amount.vue';
import BillRow from '@/components/BillRow.vue';
import CountStage from '@/components/CountStage.vue';
import CycleRows from '@/components/CycleRows.vue';
import OfflineBar from '@/components/OfflineBar.vue';
import OverdueRows from '@/components/OverdueRows.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import Savings from '@/components/Savings.vue';
import Split from '@/components/Split.vue';
import { useOff } from '@/lib/offline';
import { useSettled } from '@/lib/settle';
import { wide } from '@/lib/wide';
import type { HomeIndexProps } from '@/types';

const props = defineProps<HomeIndexProps>();
const off = useOff();
const bills = useSettled(() => ({ kind: props.hero.kind, overdue: props.overdue, catchUp: props.catchUp, next: props.next, more: props.more }));
</script>

<template>
    <Head title="Home" />
    <Split :stay="!bills.overdue.length">
        <template #aside>
            <CountStage :hero="hero" />
            <CycleRows v-if="wide" :auto="auto" :cycle="cycle" />
        </template>
        <OfflineBar />
        <OverdueRows v-if="bills.overdue.length" :rows="bills.overdue" :catch-up="bills.catchUp" />
        <section v-if="bills.kind === 'left'" data-move="next">
            <div class="mb-4 flex min-h-9 flex-wrap items-baseline gap-x-3 gap-y-1.5 px-4">
                <Amount v-if="left.sum" :value="left.sum" />
                <p :class="left.sum ? 'text-[15px] font-medium text-muted-foreground' : 'text-[1.75rem] leading-none font-bold'">{{ left.vary }}</p>
            </div>
            <Rows v-if="bills.next.length" title="Next to pay" :note="off ? 'Ticks are off' : 'Tick when paid'">
                <BillRow v-for="row in bills.next" :key="row.id" :row="row" group="next" />
                <Row v-if="bills.more" strong :title="`${bills.more} more in Bills`" :small="`until ${cycle.until}`" to="/bills" />
            </Rows>
        </section>
        <Savings :savings="savings" />
        <CycleRows v-if="!wide" :auto="auto" :cycle="cycle" />
    </Split>
</template>
