<script setup lang="ts">
// Savings on Home: what to put in, or that it is all in.
import { Plus } from '@lucide/vue';
import { computed } from 'vue';
import PoolRow from '@/components/PoolRow.vue';
import PutTotal from '@/components/PutTotal.vue';
import Row from '@/components/Row.vue';
import Rows from '@/components/Rows.vue';
import { useOff } from '@/lib/offline';
import { MOVED } from '@/lib/pools';
import { useSettled } from '@/lib/settle';
import type { HomeIndexProps } from '@/types';

const props = defineProps<{ savings: HomeIndexProps['savings'] }>();
const off = useOff();
const shown = useSettled(() => props.savings);
const all = computed(() => shown.value.rows.length + shown.value.more);
const quiet = computed(() => all.value - shown.value.pools);
</script>

<template>
    <Rows v-if="shown.kind === 'empty'" title="Savings pools" move="savings">
        <Row :icon="Plus" title="Add a pool" small="A name is enough to start" :to="off ? undefined : '/pools/create'" />
    </Rows>
    <section v-else data-move="savings">
        <PutTotal v-if="savings.total" class="mb-4" :total="savings.total" :pools="savings.pools" />
        <h2 v-else-if="shown.kind === 'done'" class="mb-4 px-4 text-[1.75rem] leading-none font-bold lg:text-[2.25rem]">Nothing left to put in</h2>
        <Rows :title="shown.kind === 'done' ? undefined : 'Savings pools'" :note="shown.kind === 'ask' ? (off ? 'Off while offline' : MOVED) : undefined">
            <PoolRow v-for="pool in shown.rows" :key="pool.id" :pool="pool" place="home" :data-move="`pool-${pool.id}`" />
            <Row strong :title="all === 1 ? 'Your pool' : `All ${all} pools`" :small="shown.kind === 'ask' && quiet > 0 ? `${quiet} ask for nothing now` : undefined" to="/pools" />
        </Rows>
    </section>
</template>
