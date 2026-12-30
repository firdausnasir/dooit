<script setup lang="ts">
// The pools under the bills: what to put in, or one row that leads to them. They come
// second, so the sum is small print and a pool is one low row. The rest is on Pools.
import { Plus } from '@lucide/vue';
import { computed } from 'vue';
import PoolRow from '@/components/PoolRow.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { useOff } from '@/lib/offline';
import { useSettled } from '@/lib/settle';
import type { Savings } from '@/types';

const props = defineProps<{ savings: Savings }>();
const off = useOff();
const shown = useSettled(() => props.savings);
const all = computed(() => shown.value.rows.length + shown.value.more);
const note = computed(() => {
    if (props.savings.total) return `MYR ${props.savings.total} to put in`;
    return shown.value.kind === 'done' ? 'Nothing left to put in' : undefined;
});
</script>

<template>
    <Rows title="Savings pools" :note="note" move="savings">
        <Row v-if="shown.kind === 'empty'" :icon="Plus" title="Add a pool" small="A name is enough to start" :to="off ? undefined : '/pools/create'" />
        <template v-else>
            <PoolRow v-for="pool in shown.rows" :key="pool.id" :pool="pool" place="bills" :data-move="`pool-${pool.id}`" />
            <Row strong :title="all === 1 ? 'Your pool' : `All ${all} pools`" to="/pools" />
        </template>
    </Rows>
</template>
