<script setup lang="ts">
// Every bill on a phone, by what it needs from him. BillTable has the same on a desktop.
import { computed } from 'vue';
import AllDone from '@/components/AllDone.vue';
import BillRow from '@/components/BillRow.vue';
import EndedBills from '@/components/EndedBills.vue';
import Fold from '@/components/Fold.vue';
import ListHead from '@/components/ListHead.vue';
import OverdueRows from '@/components/OverdueRows.vue';
import Rows from '@/components/Rows.vue';
import { EARLY } from '@/lib/bills';
import { useOff } from '@/lib/offline';
import { useSettled } from '@/lib/settle';
import type { BillsList } from '@/types';

const props = defineProps<{ list: BillsList }>();
const off = useOff();
const shown = useSettled(() => props.list);

const BANK = 'Dooit cannot see your bank, so it assumes. If one did not go through, tap Not paid?';
const note = computed(() => (off.value ? 'Ticks are off' : 'Tick when paid'));
const auto = computed(() => shown.value.auto.assumed.length + shown.value.auto.coming.length);
const toCome = computed(() => (props.list.auto.coming.length ? `${props.list.auto.coming.length} more will pay by themselves` : ''));
</script>

<template>
    <!-- The count and the money follow a press at once. The rows follow when the ring has been seen. -->
    <section v-if="list.hero.kind === 'left' || shown.hero.kind === 'left'" data-move="left" class="space-y-7">
        <div>
            <ListHead title="Left to pay" :count="list.hero.count" :note="shown.overdue.length ? undefined : note">
                <span class="text-[15px]"><b v-if="list.left.sum" class="font-semibold text-foreground tabular-nums">MYR {{ list.left.sum }}</b> {{ list.left.vary }}</span>
            </ListHead>
            <Rows v-if="shown.next.length && !shown.overdue.length"><BillRow v-for="row in shown.next" :key="row.id" :row="row" group="next" /></Rows>
        </div>
        <template v-if="shown.overdue.length">
            <OverdueRows :rows="shown.overdue" :catch-up="shown.catchUp" />
            <Rows v-if="shown.next.length" title="Next to pay" :count="shown.next.length" :note="note" move="next">
                <BillRow v-for="row in shown.next" :key="row.id" :row="row" group="next" />
            </Rows>
        </template>
    </section>
    <section v-else-if="shown.hero.kind === 'nothing'" data-move="left">
        <ListHead title="Left to pay" :count="0">
            <span class="text-[15px]">{{ shown.hero.line }}</span>
        </ListHead>
        <AllDone title="Nothing left to pay" :small="toCome" />
    </section>

    <Rows v-if="shown.later.length" :title="`After ${shown.cycle.until}`" :count="shown.later.length" note="Not in the count" :small="off ? undefined : EARLY" move="later">
        <BillRow v-for="row in shown.later" :key="row.id" :row="row" group="later" />
    </Rows>
    <Rows v-if="auto" title="Pays by itself" :count="auto" :small="shown.auto.assumed.length ? BANK : undefined" move="auto">
        <BillRow v-for="row in shown.auto.assumed" :key="row.id" :row="row" group="auto" />
        <Fold v-if="shown.auto.coming.length" row :title="`${shown.auto.coming.length} still to come`" :small="shown.auto.first && `Next: ${shown.auto.first}`">
            <BillRow v-for="row in shown.auto.coming" :key="row.id" :row="row" group="coming" />
        </Fold>
    </Rows>
    <Rows v-if="shown.paid.length" title="Paid" :count="shown.paid.length" note="In this cycle" move="paid">
        <BillRow v-for="row in shown.paid" :key="row.id" :row="row" group="paid" />
    </Rows>
    <EndedBills :rows="shown.ended" />
</template>
