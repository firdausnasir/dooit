<script setup lang="ts">
// The pools, by what they need: something to put in, nothing for now, and closed.
import { computed } from 'vue';
import AllDone from '@/components/AllDone.vue';
import Fold from '@/components/Fold.vue';
import Nothing from '@/components/Nothing.vue';
import PoolRow from '@/components/PoolRow.vue';
import PutTotal from '@/components/PutTotal.vue';
import Rows from '@/components/Rows.vue';
import { useOff } from '@/lib/offline';
import { MOVED, isAllIn } from '@/lib/pools';
import { useSettled } from '@/lib/settle';
import { wide } from '@/lib/wide';
import type { PoolsList } from '@/types';

const props = defineProps<{ list: PoolsList; on?: number }>();
const off = useOff();
const shown = useSettled(() => props.list);
const empty = computed(() => !shown.value.ask.length && !shown.value.others.length && !shown.value.closed.length);
</script>

<template>
    <Nothing v-if="empty" title="No pools yet" text="A name is enough to start." />
    <template v-else>
        <div v-if="!wide && list.total" data-move="total"><PutTotal :total="list.total" :pools="list.ask.length" /></div>
        <AllDone v-else-if="!wide && isAllIn(list)" title="Nothing left to put in" />
        <Rows
            v-if="shown.ask.length"
            :title="wide ? 'To put in this cycle' : 'To put in'"
            :count="wide ? shown.ask.length : undefined"
            :note="off ? 'Off while offline' : MOVED"
            move="ask"
        >
            <PoolRow v-for="pool in shown.ask" :key="pool.id" :pool="pool" place="pools" :on="pool.id === on" :data-move="`ask-${pool.id}`" />
        </Rows>
        <Rows v-if="shown.others.length" title="Other pools" :count="shown.others.length" move="others">
            <PoolRow v-for="pool in shown.others" :key="pool.id" :pool="pool" place="pools" :on="pool.id === on" :data-move="`others-${pool.id}`" />
        </Rows>
        <Fold v-if="shown.closed.length" title="Closed" :count="shown.closed.length" data-move="closed">
            <Rows><PoolRow v-for="pool in shown.closed" :key="pool.id" :pool="pool" place="pools" :on="pool.id === on" /></Rows>
        </Fold>
    </template>
</template>
