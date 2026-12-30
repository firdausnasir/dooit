<script setup lang="ts">
// Every bill on a phone, by what it needs from him. BillTable has the same on a desktop.
import { computed } from 'vue';
import BillRow from '@/components/BillRow.vue';
import EndedBills from '@/components/EndedBills.vue';
import Fold from '@/components/Fold.vue';
import OverdueRows from '@/components/OverdueRows.vue';
import Rows from '@/components/Rows.vue';
import { BANK, EARLY, assumedIn } from '@/lib/bills';
import { useOff } from '@/lib/offline';
import { useSettled } from '@/lib/settle';
import type { BillsList } from '@/types';

const props = defineProps<{ list: BillsList }>();
const off = useOff();
const shown = useSettled(() => props.list);

/** How many of the bills that are coming up stand open. The rest is one tap away. */
const FEW = 5;
const few = computed(() => {
    const { ahead } = shown.value;
    let n = Math.min(FEW, ahead.length);
    while (n < ahead.length && ahead[n].day === ahead[n - 1].day) n++; // the ones on the same day as the fifth
    return n;
});
const assumed = computed(() => assumedIn(shown.value.done));
</script>

<template>
    <OverdueRows v-if="shown.overdue.length" :rows="shown.overdue" :catch-up="shown.catchUp" />
    <Rows v-if="shown.next.length" title="To pay" :count="shown.next.length" :note="off ? 'Ticks are off' : 'Tick when paid'" move="next">
        <BillRow v-for="row in shown.next" :key="row.id" :row="row" group="next" />
    </Rows>
    <Rows v-if="shown.ahead.length" title="Coming up" :count="shown.ahead.length" :note="off ? undefined : EARLY" move="ahead">
        <BillRow v-for="row in shown.ahead.slice(0, few)" :key="row.id" :row="row" group="ahead" />
        <Fold v-if="shown.ahead.length > few" row :title="`${shown.ahead.length - few} more`">
            <BillRow v-for="row in shown.ahead.slice(few)" :key="row.id" :row="row" group="ahead" />
        </Fold>
    </Rows>
    <Fold v-if="shown.done.length" title="Done" :count="shown.done.length" :small="assumed ? `${assumed} assumed paid` : undefined" data-move="done">
        <Rows>
            <template v-if="assumed" #head>
                <p class="mb-2.5 px-4 text-[13px] leading-snug text-muted-foreground">{{ BANK }}</p>
            </template>
            <BillRow v-for="row in shown.done" :key="row.id" :row="row" group="done" />
        </Rows>
    </Fold>
    <EndedBills :rows="shown.ended" />
</template>
