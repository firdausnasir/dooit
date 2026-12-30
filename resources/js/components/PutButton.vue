<script setup lang="ts">
// The one press on a pool. It holds the amount that it records, in the words of something
// already done, and has an outline like the open ring: something is waiting. quiet: it stands
// under the bills, and the rings of the bills are what has to be seen first. A pool that
// asks for nothing has "Add" in the same place, which asks for the amount.
import { Check } from '@lucide/vue';
import { computed } from 'vue';
import { Button } from '@/components/ui/button';
import { show } from '@/lib/dialogs';
import { useOff } from '@/lib/offline';
import { putIn, rowOf } from '@/lib/pools';
import { pressed } from '@/lib/settle';
import type { PoolRow } from '@/types';

const props = defineProps<{ pool: PoolRow; quiet?: boolean }>();
const off = useOff();

const done = computed(() => !!props.pool.asks && pressed.value.includes(rowOf(props.pool.id)));
const label = computed(() => {
    const { name, asks } = props.pool;
    if (done.value) return `MYR ${asks} is in ${name}`;
    return asks ? `I put in ${asks}, into ${name}` : `Add money to ${name}`;
});
const variant = computed(() => {
    if (done.value) return 'neon';
    return props.pool.asks && !props.quiet ? 'ring' : 'secondary';
});
const press = () => (props.pool.asks ? putIn(props.pool) : show({ kind: 'put', pool: props.pool }));
</script>

<template>
    <Button
        :variant="variant"
        size="pill"
        class="tabular-nums"
        :class="pool.asks ? 'min-w-35 max-[359px]:min-w-31 max-[359px]:px-2.5' : 'min-w-20'"
        :disabled="off"
        :aria-disabled="done || undefined"
        :aria-label="label"
        @click="press"
    >
        <Check v-if="done" class="size-5 animate-pop" stroke-width="3" aria-hidden="true" />
        <template v-else>{{ pool.asks ? `I put in ${pool.asks}` : 'Add' }}</template>
    </Button>
</template>
