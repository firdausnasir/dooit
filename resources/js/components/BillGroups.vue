<script setup lang="ts">
// Every bill on a phone, by what it needs from him. BillTable has the same on a desktop.
import { computed } from 'vue';
import BillRow from '@/components/BillRow.vue';
import EndedBills from '@/components/EndedBills.vue';
import Fold from '@/components/Fold.vue';
import GroupHead from '@/components/GroupHead.vue';
import OverdueRows from '@/components/OverdueRows.vue';
import Rows from '@/components/Rows.vue';
import { BANK, SOON, assumedIn, splitAhead } from '@/lib/bills';
import { useOff } from '@/lib/offline';
import { useSettled } from '@/lib/settle';
import type { BillsList } from '@/types';

const props = defineProps<{ list: BillsList }>();
const off = useOff();
const shown = useSettled(() => props.list);
const ahead = computed(() => splitAhead(shown.value.ahead));

/** How many of the later bills stand open. The rest is one tap away. */
const FEW = 5;
const few = computed(() => {
    const { later } = ahead.value;
    let n = Math.min(FEW, later.length);
    while (n < later.length && later[n].day === later[n - 1].day) n++; // the ones on the same day as the fifth
    return n;
});
const assumed = computed(() => assumedIn(shown.value.done));
</script>

<template>
    <OverdueRows v-if="shown.overdue.length" :rows="shown.overdue" :catch-up="shown.catchUp" />
    <Rows v-if="shown.next.length" move="next">
        <template #head><GroupHead title="To pay" :count="shown.next.length" look="now" :note="off ? 'Ticks are off' : 'Tick when paid'" /></template>
        <BillRow v-for="row in shown.next" :key="row.id" :row="row" group="next" look="now" />
    </Rows>
    <Rows v-if="ahead.soon.length" move="soon">
        <template #head><GroupHead title="Coming up" :count="ahead.soon.length" look="now" :note="SOON" /></template>
        <BillRow v-for="row in ahead.soon" :key="row.id" :row="row" group="soon" look="now" />
    </Rows>
    <Rows v-if="ahead.later.length" move="later">
        <template #head><GroupHead title="Later" :count="ahead.later.length" look="later" /></template>
        <BillRow v-for="row in ahead.later.slice(0, few)" :key="row.id" :row="row" group="later" look="later" />
        <Fold v-if="ahead.later.length > few" row :title="`${ahead.later.length - few} more`">
            <BillRow v-for="row in ahead.later.slice(few)" :key="row.id" :row="row" group="later" look="later" />
        </Fold>
    </Rows>
    <Fold v-if="shown.done.length" title="Done" :count="shown.done.length" :small="assumed ? `${assumed} assumed paid` : undefined" data-move="done">
        <Rows>
            <template v-if="assumed" #head>
                <p class="mb-2.5 px-4 text-[13px] leading-snug text-muted-foreground">{{ BANK }}</p>
            </template>
            <BillRow v-for="row in shown.done" :key="row.id" :row="row" group="done" look="done" />
        </Rows>
    </Fold>
    <EndedBills :rows="shown.ended" />
</template>
